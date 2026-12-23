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

func membersOf(ids ...string) []memberModel {
	var m []memberModel
	for _, id := range ids {
		m = append(m, memberModel{UserID: types.StringValue(id)})
	}
	return m
}

func memberIDs(members []memberModel) string {
	var ids []string
	for _, m := range members {
		ids = append(ids, m.UserID.ValueString())
	}
	return strings.Join(ids, ",")
}

// teamWithMembers returns a resource backed by a mock API holding team "t1"
// with the given members, and an empty state for it.
func teamWithMembers(t *testing.T, userIDs ...int) (*teamResource, tfsdk.State) {
	members := []any{}
	for _, id := range userIDs {
		members = append(members, map[string]any{"userId": id})
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"teamPermissions": []any{
			map[string]any{"team": map[string]any{"id": "t1", "name": "team", "members": members}},
		}}})
	}))
	t.Cleanup(srv.Close)

	r := &teamResource{client: client.New("acc-org", "acc-token", srv.URL)}
	var sr resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &sr)
	return r, tfsdk.State{Schema: sr.Schema, Raw: tftypes.NewValue(sr.Schema.Type().TerraformType(context.Background()), nil)}
}

func TestTeamResource_Read_Members(t *testing.T) {
	cases := []struct {
		name  string
		prior []memberModel
		api   []int
		want  string
	}{
		{"config order kept", membersOf("30", "10", "20"), []int{10, 20, 30}, "30,10,20"},
		{"removed outside Terraform", membersOf("30", "10"), []int{10}, "10"},
		{"added outside Terraform", membersOf("30", "10"), []int{5, 10, 30, 7}, "30,10,5,7"},
		{"all removed", membersOf("30"), nil, ""},
		{"not declared", nil, []int{10}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			r, state := teamWithMembers(t, tc.api...)
			if diags := state.Set(ctx, teamResourceModel{
				ID: types.StringValue("t1"), Name: types.StringValue("team"), Members: tc.prior,
			}); diags.HasError() {
				t.Fatal(diags)
			}
			resp := &resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			var got teamResourceModel
			resp.State.Get(ctx, &got)
			if ids := memberIDs(got.Members); ids != tc.want {
				t.Errorf("members = %q, want %q", ids, tc.want)
			}
		})
	}
}

func TestTeamResource_ImportState_Members(t *testing.T) {
	ctx := context.Background()
	r, state := teamWithMembers(t, 30, 9, 10)
	resp := &resource.ImportStateResponse{State: state}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "t1"}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	var got teamResourceModel
	resp.State.Get(ctx, &got)
	if ids := memberIDs(got.Members); ids != "9,10,30" {
		t.Errorf("members = %q, want 9,10,30", ids)
	}
}
