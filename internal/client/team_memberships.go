package client

import (
	"context"
	"fmt"
	"sort"
	"strconv"

	"github.com/dagster-io/terraform-provider-dagsterplus/internal/client/schema"
)

// AddUserToTeam adds a user to a team.
func (c *Client) AddUserToTeam(ctx context.Context, teamID, userID string) error {
	intUserID, err := strconv.Atoi(userID)
	if err != nil {
		return fmt.Errorf("AddUserToTeam: invalid userId %q: %w", userID, err)
	}
	resp, err := schema.AddMemberToTeam(ctx, c.gqlClient(""), teamID, intUserID)
	if err != nil {
		return fmt.Errorf("AddUserToTeam: %w", err)
	}
	switch r := resp.AddMemberToTeam.(type) {
	case *schema.AddMemberToTeamAddMemberToTeamAddMemberToTeamSuccess:
		return nil
	case *schema.AddMemberToTeamAddMemberToTeamPythonError:
		return fmt.Errorf("AddUserToTeam: %s", r.Message)
	case *schema.AddMemberToTeamAddMemberToTeamUnauthorizedError:
		return fmt.Errorf("AddUserToTeam: %s", r.Message)
	case *schema.AddMemberToTeamAddMemberToTeamUserLimitError:
		return fmt.Errorf("AddUserToTeam: %s", r.Message)
	default:
		return fmt.Errorf("AddUserToTeam: unexpected result type %T", resp.AddMemberToTeam)
	}
}

// ListTeamMembers returns the IDs of a team's members in ascending order.
func (c *Client) ListTeamMembers(ctx context.Context, teamID string) ([]string, error) {
	resp, err := schema.ListTeamMembers(ctx, c.gqlClient(""))
	if err != nil {
		return nil, fmt.Errorf("ListTeamMembers: %w", err)
	}
	for _, tp := range resp.TeamPermissions {
		if tp.Team.Id != teamID {
			continue
		}
		ids := make([]int, len(tp.Team.Members))
		for i, m := range tp.Team.Members {
			ids[i] = m.UserId
		}
		sort.Ints(ids)
		result := make([]string, len(ids))
		for i, id := range ids {
			result[i] = strconv.Itoa(id)
		}
		return result, nil
	}
	return nil, fmt.Errorf("ListTeamMembers: team %q not found", teamID)
}

// RemoveUserFromTeam removes a user from a team.
func (c *Client) RemoveUserFromTeam(ctx context.Context, teamID, userID string) error {
	intUserID, err := strconv.Atoi(userID)
	if err != nil {
		return fmt.Errorf("RemoveUserFromTeam: invalid userId %q: %w", userID, err)
	}
	_, err = schema.RemoveMemberFromTeam(ctx, c.gqlClient(""), teamID, intUserID)
	if err != nil {
		return fmt.Errorf("RemoveUserFromTeam: %w", err)
	}
	return nil
}

// IsUserInTeam checks whether a user is a member of a team.
func (c *Client) IsUserInTeam(ctx context.Context, teamID, userID string) (bool, error) {
	intUserID, err := strconv.Atoi(userID)
	if err != nil {
		return false, fmt.Errorf("IsUserInTeam: invalid userId %q: %w", userID, err)
	}

	resp, err := schema.ListTeamMembers(ctx, c.gqlClient(""))
	if err != nil {
		return false, fmt.Errorf("IsUserInTeam: %w", err)
	}

	for _, tp := range resp.TeamPermissions {
		if tp.Team.Id == teamID {
			for _, m := range tp.Team.Members {
				if m.UserId == intUserID {
					return true, nil
				}
			}
			return false, nil
		}
	}
	return false, nil
}
