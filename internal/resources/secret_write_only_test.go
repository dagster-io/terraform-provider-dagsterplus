package resources

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dagster-io/terraform-provider-dagsterplus/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// secretFixture is a secret resource backed by a mock API that stores one
// secret, whose current value is in stored.
type secretFixture struct {
	*secretResource
	t      *testing.T
	empty  tfsdk.State
	stored string
}

func newSecretFixture(t *testing.T, stored string) *secretFixture {
	f := &secretFixture{t: t, stored: stored}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if v, ok := body.Variables["secretValue"].(string); ok {
			f.stored = v
		}
		secret := map[string]any{"id": "s1", "secretName": "KEY", "secretValue": f.stored, "locationNames": []any{}}
		saved := map[string]any{"__typename": "CreateOrUpdateSecretSuccess", "secret": secret}
		var data map[string]any
		switch {
		case strings.Contains(body.Query, "CreateSecret"):
			data = map[string]any{"createSecret": saved}
		case strings.Contains(body.Query, "UpdateSecret"):
			data = map[string]any{"updateSecret": saved}
		default:
			data = map[string]any{"secretsOrError": map[string]any{"__typename": "Secrets", "secrets": []any{secret}}}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	t.Cleanup(srv.Close)

	f.secretResource = &secretResource{client: client.New("acc-org", "acc-token", srv.URL)}
	var sr resource.SchemaResponse
	f.Schema(context.Background(), resource.SchemaRequest{}, &sr)
	f.empty = tfsdk.State{Schema: sr.Schema, Raw: tftypes.NewValue(sr.Schema.Type().TerraformType(context.Background()), nil)}
	return f
}

// state builds a state holding a secret with the given value attributes.
func (f *secretFixture) state(value, valueWO types.String, version types.Int64) tfsdk.State {
	s := f.empty
	if diags := s.Set(context.Background(), SecretResourceModel{
		ID: types.StringValue("s1"), SecretName: types.StringValue("KEY"),
		SecretValue: value, SecretValueWO: valueWO, SecretValueWOVersion: version,
		LocationNames: types.ListNull(types.StringType),
	}); diags.HasError() {
		f.t.Fatal(diags)
	}
	return s
}

// planAndConfig builds the plan and config for the given value attributes. As
// in Terraform, the write-only value is only present in config.
func (f *secretFixture) planAndConfig(value, valueWO types.String, version types.Int64) (tfsdk.Plan, tfsdk.Config) {
	plan := f.state(value, types.StringNull(), version)
	config := f.state(value, valueWO, version)
	return tfsdk.Plan{Schema: plan.Schema, Raw: plan.Raw}, tfsdk.Config{Schema: config.Schema, Raw: config.Raw}
}

func (f *secretFixture) checkState(s tfsdk.State, want types.String) {
	f.t.Helper()
	var m SecretResourceModel
	if diags := s.Get(context.Background(), &m); diags.HasError() {
		f.t.Fatal(diags)
	}
	if !m.SecretValue.Equal(want) || !m.SecretValueWO.IsNull() {
		f.t.Errorf("state secret_value = %v, secret_value_wo = %v; want %v and null", m.SecretValue, m.SecretValueWO, want)
	}
}

func TestSecretResource_WriteOnly_CreateAndRead(t *testing.T) {
	ctx := context.Background()
	f := newSecretFixture(t, "")
	plan, config := f.planAndConfig(types.StringNull(), types.StringValue("hunter2"), types.Int64Value(1))
	created := &resource.CreateResponse{State: f.empty}
	f.Create(ctx, resource.CreateRequest{Plan: plan, Config: config}, created)
	if created.Diagnostics.HasError() {
		t.Fatal(created.Diagnostics)
	}
	if f.stored != "hunter2" {
		t.Errorf("stored value = %q, want hunter2", f.stored)
	}
	f.checkState(created.State, types.StringNull())

	read := &resource.ReadResponse{State: created.State}
	f.Read(ctx, resource.ReadRequest{State: created.State}, read)
	if read.Diagnostics.HasError() {
		t.Fatal(read.Diagnostics)
	}
	f.checkState(read.State, types.StringNull())
}

func TestSecretResource_WriteOnly_NullValue(t *testing.T) {
	f := newSecretFixture(t, "")
	plan, config := f.planAndConfig(types.StringNull(), types.StringNull(), types.Int64Null())
	resp := &resource.CreateResponse{State: f.empty}
	f.Create(context.Background(), resource.CreateRequest{Plan: plan, Config: config}, resp)
	if !resp.Diagnostics.HasError() {
		t.Error("expected an error when no value is set")
	}
}

func TestSecretResource_Update_Value(t *testing.T) {
	null, v1, v2 := types.StringNull(), types.Int64Value(1), types.Int64Value(2)
	old, updated := types.StringValue("old"), types.StringValue("new")
	cases := []struct {
		name         string
		stateValue   types.String
		stateVersion types.Int64
		value        types.String
		valueWO      types.String
		version      types.Int64
		wantStored   string
		wantState    types.String
	}{
		{"secret_value", old, types.Int64Null(), updated, null, types.Int64Null(), "new", updated},
		{"move to write-only", old, types.Int64Null(), null, updated, types.Int64Null(), "new", null},
		{"version changed", null, v1, null, updated, v2, "new", null},
		{"version unchanged keeps stored value", null, v1, null, updated, v1, "old", null},
		{"move back to secret_value", null, v1, updated, null, types.Int64Null(), "new", updated},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newSecretFixture(t, "old")
			plan, config := f.planAndConfig(tc.value, tc.valueWO, tc.version)
			state := f.state(tc.stateValue, null, tc.stateVersion)
			resp := &resource.UpdateResponse{State: state}
			f.Update(context.Background(), resource.UpdateRequest{Plan: plan, Config: config, State: state}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if f.stored != tc.wantStored {
				t.Errorf("stored value = %q, want %q", f.stored, tc.wantStored)
			}
			f.checkState(resp.State, tc.wantState)
		})
	}
}
