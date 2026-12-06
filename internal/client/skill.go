package client

import (
	"context"
	"fmt"
	"net/http"
)

// SkillFile is a file of a skill version. Digest is the sha256 of its bytes.
type SkillFile struct {
	Path       string `json:"path"`
	Digest     string `json:"digest"`
	Size       int64  `json:"size"`
	Executable bool   `json:"executable"`
}

// Skill is a skill as the API returns it. Version is its latest upload; Files,
// Name, Description and Fingerprint are the published version's, or the
// latest's while none is published.
type Skill struct {
	ID               string       `json:"id"`
	Name             string       `json:"name"`
	Description      string       `json:"description"`
	Version          int          `json:"version"`
	PublishedVersion *int         `json:"published_version"`
	Enabled          bool         `json:"enabled"`
	Files            []SkillFile  `json:"files"`
	Fingerprint      *string      `json:"fingerprint"`
	DeploymentIDs    []string     `json:"deployment_ids"`
	Assignments      []Assignment `json:"assignments"`
	AssignAll        bool         `json:"assign_all"`
	Risk             *string      `json:"risk"`
	Status           string       `json:"status"`
	ScanState        *string      `json:"scan_state"`
}

type SkillVersion struct {
	Version int         `json:"version"`
	Files   []SkillFile `json:"files"`
}

// SkillUpdate is a patch: an absent key is left as it is.
type SkillUpdate struct {
	DeploymentIDs *[]string     `json:"deployment_ids,omitempty"`
	Assignments   *[]Assignment `json:"assignments,omitempty"`
	AssignAll     *bool         `json:"assign_all,omitempty"`
	Enabled       *bool         `json:"enabled,omitempty"`
}

type skillVersionListResponse struct {
	Items    []SkillVersion `json:"items"`
	NextPage *string        `json:"next_page"`
}

const skillsEndpoint = "/v1/skills"

// CreateSkill uploads a skill zip as its version 1.
func CreateSkill(ctx context.Context, c *Client, bundle []byte) (*Skill, error) {
	var skill Skill
	if err := c.doUpload(ctx, http.MethodPost, skillsEndpoint, "file", "skill.zip", bundle, &skill); err != nil {
		return nil, err
	}
	return &skill, nil
}

// UploadSkillContent adds a version, unless bundle holds the latest version's
// files.
func UploadSkillContent(ctx context.Context, c *Client, id string, bundle []byte) (*Skill, error) {
	var skill Skill
	path := fmt.Sprintf("%s/%s/content", skillsEndpoint, id)
	if err := c.doUpload(ctx, http.MethodPut, path, "file", "skill.zip", bundle, &skill); err != nil {
		return nil, err
	}
	return &skill, nil
}

func GetSkill(ctx context.Context, c *Client, id string) (*Skill, error) {
	var skill Skill
	if err := c.doRequest(ctx, http.MethodGet, skillsEndpoint+"/"+id, nil, &skill); err != nil {
		return nil, err
	}
	return &skill, nil
}

func ListSkillVersions(ctx context.Context, c *Client, id string) ([]SkillVersion, error) {
	path := fmt.Sprintf("%s/%s/versions", skillsEndpoint, id)
	return collectPages(func(cursor string) ([]SkillVersion, *string, error) {
		var resp skillVersionListResponse
		if err := c.doRequest(ctx, http.MethodGet, withCursor(path, cursor), nil, &resp); err != nil {
			return nil, nil, err
		}
		return resp.Items, resp.NextPage, nil
	})
}

func UpdateSkill(ctx context.Context, c *Client, id string, input *SkillUpdate) (*Skill, error) {
	var skill Skill
	if err := c.doRequest(ctx, http.MethodPatch, skillsEndpoint+"/"+id, input, &skill); err != nil {
		return nil, err
	}
	return &skill, nil
}

func PublishSkill(ctx context.Context, c *Client, id string, version int) (*Skill, error) {
	var skill Skill
	path := fmt.Sprintf("%s/%s/publish", skillsEndpoint, id)
	if err := c.doRequest(ctx, http.MethodPost, path, map[string]int{"version": version}, &skill); err != nil {
		return nil, err
	}
	return &skill, nil
}

func DeleteSkill(ctx context.Context, c *Client, id string) error {
	return c.doRequest(ctx, http.MethodDelete, skillsEndpoint+"/"+id, nil, nil)
}
