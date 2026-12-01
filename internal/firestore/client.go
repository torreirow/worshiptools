// Package firestore is a read client for the WorshipTools Firestore data
// (order of service and role assignments). It authenticates with the Firebase
// ID token produced by internal/auth.
package firestore

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/torreirow/worshiptools/internal/auth"
	"github.com/torreirow/worshiptools/internal/model"
)

// DefaultBase is the live Firestore REST base URL.
const DefaultBase = "https://firestore.googleapis.com/v1"

// Client reads Firestore documents for a single account.
type Client struct {
	HTTP    *http.Client
	Base    string
	Account string

	ex    *auth.Exchanger
	token auth.TokenFunc
	now   func() time.Time // injectable clock for tests
}

// New returns a Firestore client. ex performs the Firebase exchange; token
// supplies the weAuthToken it exchanges.
func New(account string, ex *auth.Exchanger, token auth.TokenFunc) *Client {
	return &Client{
		HTTP:    &http.Client{Timeout: 20 * time.Second},
		Base:    DefaultBase,
		Account: account,
		ex:      ex,
		token:   token,
		now:     time.Now,
	}
}

func (c *Client) session(ctx context.Context) (auth.Session, error) {
	tok, err := c.token()
	if err != nil {
		return auth.Session{}, err
	}
	return c.ex.Session(ctx, tok, c.now())
}

func (c *Client) firestoreDocURL(projectID, docPath string) string {
	return fmt.Sprintf("%s/projects/%s/databases/(default)/documents/%s", c.Base, projectID, docPath)
}

func (c *Client) getDoc(ctx context.Context, sess auth.Session, docPath string) (map[string]any, error) {
	u := c.firestoreDocURL(sess.ProjectID, docPath)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+sess.IDToken)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &auth.HTTPError{Status: resp.StatusCode, URL: u, Body: strings.TrimSpace(string(data))}
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	return doc, nil
}

// OrderOfService returns a service's order of service (the cuelist data.cues)
// and whether it is empty (a candidate for apply-example-order).
func (c *Client) OrderOfService(ctx context.Context, serviceID string) (cues []model.Cue, empty bool, err error) {
	sess, err := c.session(ctx)
	if err != nil {
		return nil, false, err
	}
	doc, err := c.getDoc(ctx, sess, fmt.Sprintf("accounts/%s/cuelists/%s", c.Account, serviceID))
	if err != nil {
		return nil, false, err
	}
	return ExtractCues(doc), IsEmptyOrderOfService(doc), nil
}

// UpdateServiceMetadata writes the service name and/or notes to the cuelist via
// a masked Firestore PATCH. Empty fields are skipped; if both are empty it is a
// no-op. This is a WRITE.
func (c *Client) UpdateServiceMetadata(ctx context.Context, serviceID, name, notes string) error {
	fields := map[string]any{}
	var masks []string
	if name != "" {
		fields["name"] = map[string]any{"stringValue": name}
		masks = append(masks, "name")
	}
	if notes != "" {
		fields["service"] = map[string]any{"mapValue": map[string]any{"fields": map[string]any{
			"notes": map[string]any{"stringValue": notes},
		}}}
		masks = append(masks, "service.notes")
	}
	if len(masks) == 0 {
		return nil
	}

	sess, err := c.session(ctx)
	if err != nil {
		return err
	}
	q := url.Values{}
	for _, m := range masks {
		q.Add("updateMask.fieldPaths", m)
	}
	u := c.firestoreDocURL(sess.ProjectID, fmt.Sprintf("accounts/%s/cuelists/%s", c.Account, serviceID)) + "?" + q.Encode()

	buf, err := json.Marshal(map[string]any{"fields": fields})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, u, bytes.NewReader(buf))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+sess.IDToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &auth.HTTPError{Status: resp.StatusCode, URL: u, Body: strings.TrimSpace(string(data))}
	}
	return nil
}

// ApplyExampleOrder writes the given order-of-service data (the Firestore
// `data` map value, e.g. from order_template.json) to a service's cuelist via a
// masked PATCH on `data`. Name, notes and the people subcollection are left
// untouched. This is a WRITE.
func (c *Client) ApplyExampleOrder(ctx context.Context, serviceID string, templateData json.RawMessage) error {
	sess, err := c.session(ctx)
	if err != nil {
		return err
	}
	u := c.firestoreDocURL(sess.ProjectID, fmt.Sprintf("accounts/%s/cuelists/%s", c.Account, serviceID)) +
		"?updateMask.fieldPaths=data"

	body, err := json.Marshal(map[string]any{"fields": map[string]any{"data": templateData}})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, u, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+sess.IDToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &auth.HTTPError{Status: resp.StatusCode, URL: u, Body: strings.TrimSpace(string(data))}
	}
	return nil
}

// ServiceTime is the time of day given to newly created services.
const ServiceTime = "10:00"

// CreateService creates a new, empty service for date (YYYY-MM-DD) by cloning a
// template cuelist and setting its name, notes and time. Songs and assigned
// people are cleared. It returns the new service id. This is a WRITE (mirrors
// create_service.py).
func (c *Client) CreateService(ctx context.Context, templateID, date, name, notes string) (string, error) {
	sess, err := c.session(ctx)
	if err != nil {
		return "", err
	}
	tmpl, err := c.getDoc(ctx, sess, fmt.Sprintf("accounts/%s/cuelists/%s", c.Account, templateID))
	if err != nil {
		return "", fmt.Errorf("load template %s: %w", templateID, err)
	}
	doc, err := cloneDoc(tmpl)
	if err != nil {
		return "", err
	}
	fields := mapAt(doc, "fields")
	if fields == nil {
		return "", fmt.Errorf("template has no fields")
	}

	setStringField(fields, "name", name)
	serviceFields := mapAt(mapAt(mapAt(fields, "service"), "mapValue"), "fields")
	if serviceFields != nil {
		setStringField(serviceFields, "notes", notes)
		if vals, ok := mapAt(mapAt(serviceFields, "times"), "arrayValue")["values"].([]any); ok {
			for _, v := range vals {
				if tf := fieldsOf(v); tf != nil {
					setStringField(tf, "time", date+"T"+ServiceTime)
				}
			}
		}
	}
	clearData(fields)
	clearGroupsPersons(fields)

	// Firestore document metadata must not be sent back on a create.
	delete(doc, "name")
	delete(doc, "createTime")
	delete(doc, "updateTime")

	newID, err := genUUID()
	if err != nil {
		return "", err
	}
	if err := c.patchDoc(ctx, sess, fmt.Sprintf("accounts/%s/cuelists/%s", c.Account, newID), map[string]any{"fields": fields}); err != nil {
		return "", err
	}
	return newID, nil
}

func (c *Client) patchDoc(ctx context.Context, sess auth.Session, docPath string, body map[string]any) error {
	u := c.firestoreDocURL(sess.ProjectID, docPath)
	buf, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, u, bytes.NewReader(buf))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+sess.IDToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &auth.HTTPError{Status: resp.StatusCode, URL: u, Body: strings.TrimSpace(string(data))}
	}
	return nil
}

func cloneDoc(doc map[string]any) (map[string]any, error) {
	b, err := json.Marshal(doc)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func setStringField(fields map[string]any, key, val string) {
	if f, ok := fields[key].(map[string]any); ok {
		f["stringValue"] = val
		return
	}
	fields[key] = map[string]any{"stringValue": val}
}

func clearData(fields map[string]any) {
	data, ok := fields["data"].(map[string]any)
	if !ok {
		return
	}
	if arr, ok := data["arrayValue"].(map[string]any); ok {
		arr["values"] = []any{}
		return
	}
	if _, ok := data["mapValue"]; ok {
		fields["data"] = map[string]any{"mapValue": map[string]any{"fields": map[string]any{}}}
	}
}

func clearGroupsPersons(fields map[string]any) {
	vals, ok := mapAt(mapAt(fields, "groups"), "arrayValue")["values"].([]any)
	if !ok {
		return
	}
	for _, g := range vals {
		rvals, ok := mapAt(mapAt(fieldsOf(g), "roles"), "arrayValue")["values"].([]any)
		if !ok {
			continue
		}
		for _, r := range rvals {
			if rf := fieldsOf(r); rf != nil {
				delete(rf, "persons")
			}
		}
	}
}

func genUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// Assignments returns the role assignments (people subcollection) for a service.
func (c *Client) Assignments(ctx context.Context, serviceID string) ([]model.Assignment, error) {
	sess, err := c.session(ctx)
	if err != nil {
		return nil, err
	}
	col, err := c.getDoc(ctx, sess, fmt.Sprintf("accounts/%s/cuelists/%s/people", c.Account, serviceID))
	if err != nil {
		return nil, err
	}
	docs, _ := col["documents"].([]any)
	out := make([]model.Assignment, 0, len(docs))
	for _, d := range docs {
		dm, ok := d.(map[string]any)
		if !ok {
			continue
		}
		fields := mapAt(dm, "fields")
		a := model.Assignment{}
		if name, ok := dm["name"].(string); ok {
			a.ID = path.Base(name)
		}
		a.User, _ = stringField(fields, "user")
		a.Role, _ = stringField(fields, "role")
		a.Status, _ = stringField(fields, "status")
		out = append(out, a)
	}
	return out, nil
}
