package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"credential-priority/internal/core"
	"credential-priority/internal/host"
)

type authMaterial struct {
	accessToken string
	accountID   string
	projectID   string
	baseURL     string
	authKind    string // auth_kind：oauth 时走 CLI chat-proxy 周账单
	userID      string // 仅 sub/subject/user_id，供 x-userid
}

type skippedAuth struct {
	AuthIndex string
	Name      string
	Provider  string
	Err       error
}

func enrichCredentialsFromAuthDocuments(ctx context.Context, client *host.Client, credentials []core.Credential) ([]core.Credential, map[string]authMaterial, []skippedAuth, error) {
	enriched := make([]core.Credential, 0, len(credentials))
	materials := make(map[string]authMaterial, len(credentials))
	skipped := make([]skippedAuth, 0)
	for _, credential := range credentials {
		rawJSON, err := readCredentialAuthJSON(ctx, client, credential.AuthIndex)
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return nil, nil, nil, err
			}
			skipped = append(skipped, skippedAuth{AuthIndex: credential.AuthIndex, Name: credential.Name, Provider: string(credential.Provider), Err: err})
			continue
		}
		enriched = append(enriched, credential)
		index := len(enriched) - 1
		if len(rawJSON) > 0 {
			enriched[index].RawJSON = rawJSON
			enriched[index].PriorityMissing = enriched[index].PriorityMissing || topLevelFieldMissing(rawJSON, "priority")
			enriched[index].Account = firstNonEmpty(enriched[index].Account, accountFromJSON(rawJSON), accountIDFromJSON(rawJSON))
			enriched[index].Email = firstNonEmpty(enriched[index].Email, emailFromJSON(rawJSON))
			if (enriched[index].PlanType == core.PlanTypeUnknown || enriched[index].PlanType == "") &&
				(credential.Provider == core.ProviderCodex ||
					(credential.Provider == "" && credential.Type == core.CredentialTypeCodex)) {
				enriched[index].PlanType = planTypeFromJSON(rawJSON)
			}
		}
		materials[credential.AuthIndex] = authMaterial{
			accessToken: accessTokenFromJSON(rawJSON),
			accountID:   accountIDFromJSON(rawJSON),
			projectID:   projectIDFromJSON(rawJSON),
			baseURL:     baseURLFromJSON(rawJSON),
			authKind:    authKindFromJSON(rawJSON),
			userID:      userIDFromJSON(rawJSON),
		}
	}
	return enriched, materials, skipped, nil
}

func planTypeFromJSON(raw json.RawMessage) core.PlanType {
	var document struct {
		PlanType core.PlanType `json:"plan_type"`
	}
	if err := json.Unmarshal(raw, &document); err != nil {
		return core.PlanTypeUnknown
	}
	switch document.PlanType {
	case core.PlanTypeFree, core.PlanTypePlus, core.PlanTypePro, core.PlanTypeTeam:
		return document.PlanType
	default:
		return core.PlanTypeUnknown
	}
}

func readCredentialAuthJSON(ctx context.Context, client *host.Client, authIndex string) (json.RawMessage, error) {
	document, err := client.GetAuth(ctx, authIndex)
	if err != nil {
		return nil, err
	}
	return physicalAuthJSON(ctx, document)
}

func physicalAuthJSON(ctx context.Context, document host.AuthDocument) (json.RawMessage, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("read auth document context: %w", err)
	}
	if strings.TrimSpace(document.Path) != "" {
		data, err := os.ReadFile(document.Path)
		if err != nil {
			return nil, fmt.Errorf("read auth document path: %w", err)
		}
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("read auth document context: %w", err)
		}
		if !json.Valid(data) {
			return nil, errors.New("auth document path contains invalid JSON")
		}
		return append(json.RawMessage(nil), data...), nil
	}
	return append(json.RawMessage(nil), document.JSON...), nil
}

func accessTokenFromJSON(raw json.RawMessage) string {
	var document struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(raw, &document); err != nil {
		return ""
	}
	return strings.TrimSpace(document.AccessToken)
}

func projectIDFromJSON(raw json.RawMessage) string {
	var document struct {
		ProjectID      string `json:"project_id"`
		QuotaProjectID string `json:"quota_project_id"`
		Project        string `json:"project"`
	}
	if err := json.Unmarshal(raw, &document); err != nil {
		return ""
	}
	for _, value := range []string{document.ProjectID, document.QuotaProjectID, document.Project} {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func accountIDFromJSON(raw json.RawMessage) string {
	var document struct {
		AccountID string `json:"account_id"`
	}
	if err := json.Unmarshal(raw, &document); err != nil {
		return ""
	}
	return strings.TrimSpace(document.AccountID)
}

func accountFromJSON(raw json.RawMessage) string {
	var document struct {
		Account string `json:"account"`
	}
	if err := json.Unmarshal(raw, &document); err != nil {
		return ""
	}
	return strings.TrimSpace(document.Account)
}

func emailFromJSON(raw json.RawMessage) string {
	var document struct {
		Email string `json:"email"`
	}
	if err := json.Unmarshal(raw, &document); err != nil {
		return ""
	}
	return strings.TrimSpace(document.Email)
}

func topLevelFieldMissing(raw json.RawMessage, field string) bool {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil {
		return false
	}
	_, ok := object[field]
	return !ok
}

func baseURLFromJSON(raw json.RawMessage) string {
	var document struct {
		BaseURL string `json:"base_url"`
	}
	if err := json.Unmarshal(raw, &document); err != nil {
		return ""
	}
	return strings.TrimSpace(document.BaseURL)
}

func authKindFromJSON(raw json.RawMessage) string {
	var document struct {
		AuthKind string `json:"auth_kind"`
	}
	if err := json.Unmarshal(raw, &document); err != nil {
		return ""
	}
	return strings.TrimSpace(document.AuthKind)
}

// userIDFromJSON 仅取非密钥 subject 字段；禁止 email/token 充当 user id。
func userIDFromJSON(raw json.RawMessage) string {
	var document struct {
		Sub     string `json:"sub"`
		Subject string `json:"subject"`
		UserID  string `json:"user_id"`
	}
	if err := json.Unmarshal(raw, &document); err != nil {
		return ""
	}
	for _, value := range []string{document.Sub, document.Subject, document.UserID} {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
