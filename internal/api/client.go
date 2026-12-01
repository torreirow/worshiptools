// Package api is a read client for the WorshipTools REST API
// (api.worship.tools). The weAuthToken is sent directly as the Bearer
// credential; no Firebase exchange is needed here (see internal/firestore for
// the Firestore side).
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/torreirow/worshiptools/internal/auth"
	"github.com/torreirow/worshiptools/internal/model"
)

// DefaultBase is the live REST base URL.
const DefaultBase = "https://api.worship.tools/v1"

// Client talks to the WorshipTools REST API for a single account.
type Client struct {
	HTTP    *http.Client
	Base    string
	Account string
	token   auth.TokenFunc
}

// New returns a Client for the given account. token supplies the weAuthToken.
func New(account string, token auth.TokenFunc) *Client {
	return &Client{
		HTTP:    &http.Client{Timeout: 20 * time.Second},
		Base:    DefaultBase,
		Account: account,
		token:   token,
	}
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	tok, err := c.token()
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Base+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+tok)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &auth.HTTPError{Status: resp.StatusCode, URL: req.URL.String(), Body: strings.TrimSpace(string(data))}
	}
	return json.Unmarshal(data, out)
}

// ListServices returns the upcoming services from the REST (Solr) index,
// ordered as the API returns them (chronological).
func (c *Client) ListServices(ctx context.Context) ([]model.Service, error) {
	var raw struct {
		Response struct {
			Docs []struct {
				ID         string   `json:"id"`
				Name       string   `json:"name"`
				Type       string   `json:"type"`
				Times      []string `json:"times"`
				RoleStatus struct {
					Accepted int `json:"accepted"`
					Waiting  int `json:"waiting"`
					Declined int `json:"declined"`
				} `json:"roleStatus"`
			} `json:"docs"`
		} `json:"response"`
	}
	// The Solr endpoint defaults to rows=10; ask for plenty so every upcoming
	// service resolves, and hide past ones.
	q := url.Values{}
	q.Set("past", "hidden")
	q.Set("sort", "times_ss asc")
	q.Set("rows", "500")
	q.Set("start", "0")
	if err := c.get(ctx, fmt.Sprintf("/account/%s/service?%s", c.Account, q.Encode()), &raw); err != nil {
		return nil, err
	}
	out := make([]model.Service, 0, len(raw.Response.Docs))
	for _, d := range raw.Response.Docs {
		out = append(out, model.Service{
			ID:    d.ID,
			Name:  d.Name,
			Type:  d.Type,
			Times: d.Times,
			Roles: model.RoleStatus{Accepted: d.RoleStatus.Accepted, Waiting: d.RoleStatus.Waiting, Declined: d.RoleStatus.Declined},
		})
	}
	return out, nil
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) (int, error) {
	tok, err := c.token()
	if err != nil {
		return 0, err
	}
	var reader io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return 0, err
		}
		reader = bytes.NewReader(buf)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.Base+path, reader)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+tok)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, &auth.HTTPError{Status: resp.StatusCode, URL: req.URL.String(), Body: strings.TrimSpace(string(data))}
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return resp.StatusCode, err
		}
	}
	return resp.StatusCode, nil
}

// Assign assigns a person to a role on a service (POST people). The endpoint is
// idempotent. It returns the new assignment id.
func (c *Client) Assign(ctx context.Context, serviceID, userID, roleID string) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	path := fmt.Sprintf("/account/%s/service/%s/people", c.Account, serviceID)
	if _, err := c.do(ctx, http.MethodPost, path, map[string]string{"user": userID, "role": roleID}, &out); err != nil {
		return "", err
	}
	return out.ID, nil
}

// Unassign removes an assignment from a service (DELETE people/{id}).
func (c *Client) Unassign(ctx context.Context, serviceID, assignmentID string) error {
	path := fmt.Sprintf("/account/%s/service/%s/people/%s", c.Account, serviceID, assignmentID)
	_, err := c.do(ctx, http.MethodDelete, path, nil, nil)
	return err
}

// RoleInfo names a role and the team it belongs to.
type RoleInfo struct {
	Team string
	Role string
}

// Roles returns a lookup from role id to its team/role names, from
// GET /account/{id}/meta/roles.
func (c *Client) Roles(ctx context.Context) (map[string]RoleInfo, error) {
	var teams []struct {
		Name  string `json:"name"`
		Roles []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"roles"`
	}
	if err := c.get(ctx, fmt.Sprintf("/account/%s/meta/roles", c.Account), &teams); err != nil {
		return nil, err
	}
	out := make(map[string]RoleInfo)
	for _, t := range teams {
		for _, r := range t.Roles {
			out[r.ID] = RoleInfo{Team: t.Name, Role: r.Name}
		}
	}
	return out, nil
}

// ListMembers returns the account's member list.
func (c *Client) ListMembers(ctx context.Context) ([]model.Member, error) {
	var raw []struct {
		ID        string `json:"id"`
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
	}
	if err := c.get(ctx, fmt.Sprintf("/account/%s/people", c.Account), &raw); err != nil {
		return nil, err
	}
	out := make([]model.Member, 0, len(raw))
	for _, m := range raw {
		out = append(out, model.Member{ID: m.ID, FirstName: m.FirstName, LastName: m.LastName})
	}
	return out, nil
}
