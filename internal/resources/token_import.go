package resources

import (
	"fmt"
	"strings"
)

// parseTokenImportID splits a token import ID of the form "<token_id>" or
// "<parent_id>/<token_id>". parentAttr names the parent in the error message.
func parseTokenImportID(id, parentAttr string) (parentID, tokenID string, err error) {
	parts := strings.Split(id, "/")
	switch {
	case len(parts) == 1 && parts[0] != "":
		return "", parts[0], nil
	case len(parts) == 2 && parts[0] != "" && parts[1] != "":
		return parts[0], parts[1], nil
	default:
		return "", "", fmt.Errorf("expected \"<%s>/<token_id>\" or \"<token_id>\", got %q", parentAttr, id)
	}
}
