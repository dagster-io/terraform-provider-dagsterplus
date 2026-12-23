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
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestParseTokenImportID(t *testing.T) {
	cases := []struct {
		id         string
		wantParent string
		wantToken  string
		wantErr    bool
	}{
		{id: "7", wantToken: "7"},
		{id: "42/7", wantParent: "42", wantToken: "7"},
		{id: "", wantErr: true},
		{id: "42/", wantErr: true},
		{id: "/7", wantErr: true},
		{id: "1/2/3", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			parent, token, err := parseTokenImportID(tc.id, "user_id")
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if parent != tc.wantParent || token != tc.wantToken {
				t.Errorf("got (%q, %q), want (%q, %q)", parent, token, tc.wantParent, tc.wantToken)
			}
		})
	}
}

// newTokenServer mocks an API holding service token "tok-1" for service user
// "su-1" and user token 7 for user 42.
func newTokenServer(t *testing.T) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)

		tokens := []any{}
		var data map[string]any
		switch {
		case strings.Contains(body.Query, "ListServiceTokens"):
			if body.Variables["serviceUserId"] == "su-1" {
				tokens = append(tokens, map[string]any{"id": "tok-1", "description": "ci", "serviceUser": map[string]any{"id": "su-1"}})
			}
			data = map[string]any{"serviceTokensOrError": map[string]any{"__typename": "ServiceTokens", "tokens": tokens}}
		case strings.Contains(body.Query, "ListUserTokens"):
			if body.Variables["userId"] == float64(42) {
				tokens = append(tokens, map[string]any{"id": 7, "description": "laptop", "user": map[string]any{"userId": 42}})
			}
			data = map[string]any{"userTokensOrError": map[string]any{"__typename": "DagsterCloudUserTokens", "tokens": tokens}}
		default:
			t.Errorf("unexpected query: %s", body.Query)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	t.Cleanup(srv.Close)
	return srv
}

// importResource runs ImportState and returns the response.
func importResource(r resource.ResourceWithImportState, id string) *resource.ImportStateResponse {
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	sch := schemaResp.Schema
	resp := &resource.ImportStateResponse{
		State: tfsdk.State{Schema: sch, Raw: tftypes.NewValue(sch.Type().TerraformType(ctx), nil)},
	}
	r.ImportState(ctx, resource.ImportStateRequest{ID: id}, resp)
	return resp
}

func TestServiceTokenResource_ImportState(t *testing.T) {
	r := &serviceTokenResource{client: client.New("acc-org", "acc-token", newTokenServer(t).URL)}

	t.Run("composite ID", func(t *testing.T) {
		resp := importResource(r, "su-1/tok-1")
		if len(resp.Diagnostics) != 0 {
			t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
		}
		var state serviceTokenResourceModel
		resp.State.Get(context.Background(), &state)
		if state.ID.ValueString() != "tok-1" || state.ServiceUserID.ValueString() != "su-1" || state.Description.ValueString() != "ci" {
			t.Errorf("unexpected state: %+v", state)
		}
	})
	t.Run("token ID alone warns", func(t *testing.T) {
		resp := importResource(r, "tok-1")
		if resp.Diagnostics.HasError() || resp.Diagnostics.WarningsCount() != 1 {
			t.Fatalf("want exactly one warning, got: %v", resp.Diagnostics)
		}
		var state serviceTokenResourceModel
		resp.State.Get(context.Background(), &state)
		if state.ID.ValueString() != "tok-1" || state.ServiceUserID.ValueString() != "" {
			t.Errorf("unexpected state: %+v", state)
		}
	})
	for _, id := range []string{"su-1/nope", "nope/tok-1", "su-1/"} {
		t.Run("error "+id, func(t *testing.T) {
			if resp := importResource(r, id); !resp.Diagnostics.HasError() {
				t.Error("expected an error")
			}
		})
	}
}

func TestUserTokenResource_ImportState(t *testing.T) {
	r := &userTokenResource{client: client.New("acc-org", "acc-token", newTokenServer(t).URL)}

	t.Run("composite ID", func(t *testing.T) {
		resp := importResource(r, "42/7")
		if len(resp.Diagnostics) != 0 {
			t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
		}
		var state userTokenResourceModel
		resp.State.Get(context.Background(), &state)
		if state.ID.ValueString() != "7" || state.UserID.ValueString() != "42" || state.Name.ValueString() != "laptop" {
			t.Errorf("unexpected state: %+v", state)
		}
	})
	t.Run("token ID alone warns", func(t *testing.T) {
		resp := importResource(r, "7")
		if resp.Diagnostics.HasError() || resp.Diagnostics.WarningsCount() != 1 {
			t.Fatalf("want exactly one warning, got: %v", resp.Diagnostics)
		}
		var state userTokenResourceModel
		resp.State.Get(context.Background(), &state)
		if state.ID.ValueString() != "7" || state.UserID.ValueString() != "" {
			t.Errorf("unexpected state: %+v", state)
		}
	})
	for _, id := range []string{"42/8", "43/7", "not-a-number/7", "/7"} {
		t.Run("error "+id, func(t *testing.T) {
			if resp := importResource(r, id); !resp.Diagnostics.HasError() {
				t.Error("expected an error")
			}
		})
	}
}
