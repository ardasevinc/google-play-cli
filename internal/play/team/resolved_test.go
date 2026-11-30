package team_test

import (
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/PollyGlot/google-play-cli/internal/testkit"

	"github.com/PollyGlot/google-play-cli/internal/play/team"
)

const devRoot = "https://androidpublisher.googleapis.com/androidpublisher/v3/developers/1234567890"

func recorder(gotURL, gotVerb *string) *http.Client {
	return &http.Client{Transport: testkit.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		*gotURL = r.URL.String()
		*gotVerb = r.Method
		return &http.Response{
			StatusCode: 200,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{}`)),
		}, nil
	})}
}

func TestAbsoluteURLsUnchanged(t *testing.T) {
	const (
		dev   = "1234567890"
		email = "dev@example.com"
		pkg   = "com.example.app"
	)
	cases := []struct {
		name     string
		call     func(*http.Client) error
		wantURL  string
		wantVerb string
	}{
		{
			name: "users.list",
			call: func(hc *http.Client) error {
				_, _, err := team.ListUsers(context.Background(), hc, dev)
				return err
			},
			wantURL:  devRoot + "/users?pageSize=100",
			wantVerb: http.MethodGet,
		},
		{
			name: "users.create",
			call: func(hc *http.Client) error {
				_, err := team.CreateUser(context.Background(), hc, dev, email, []string{"CAN_VIEW_FINANCIAL_DATA_GLOBAL"})
				return err
			},
			wantURL:  devRoot + "/users",
			wantVerb: http.MethodPost,
		},
		{
			name: "users.patch",
			call: func(hc *http.Client) error {
				_, err := team.SetUserPermissions(context.Background(), hc, dev, email, nil)
				return err
			},
			wantURL:  devRoot + "/users/dev@example.com?updateMask=developerAccountPermissions",
			wantVerb: http.MethodPatch,
		},
		{
			name: "users.delete",
			call: func(hc *http.Client) error {
				_, err := team.DeleteUser(context.Background(), hc, dev, email)
				return err
			},
			wantURL:  devRoot + "/users/dev@example.com",
			wantVerb: http.MethodDelete,
		},
		{
			name: "grants.create",
			call: func(hc *http.Client) error {
				_, err := team.CreateGrant(context.Background(), hc, dev, email, pkg, nil)
				return err
			},
			wantURL:  devRoot + "/users/dev@example.com/grants",
			wantVerb: http.MethodPost,
		},
		{
			name: "grants.patch",
			call: func(hc *http.Client) error {
				_, err := team.PatchGrant(context.Background(), hc, dev, email, pkg, nil)
				return err
			},
			wantURL:  devRoot + "/users/dev@example.com/grants/com.example.app?updateMask=appLevelPermissions",
			wantVerb: http.MethodPatch,
		},
		{
			name: "grants.delete",
			call: func(hc *http.Client) error {
				_, err := team.DeleteGrant(context.Background(), hc, dev, email, pkg)
				return err
			},
			wantURL:  devRoot + "/users/dev@example.com/grants/com.example.app",
			wantVerb: http.MethodDelete,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotURL, gotVerb string
			hc := recorder(&gotURL, &gotVerb)
			if err := tc.call(hc); err != nil {
				t.Fatalf("call: %v", err)
			}
			if gotURL != tc.wantURL {
				t.Errorf("URL = %q, want %q", gotURL, tc.wantURL)
			}
			if gotVerb != tc.wantVerb {
				t.Errorf("verb = %q, want %q", gotVerb, tc.wantVerb)
			}
		})
	}
}

func TestEmptyPathParameterFailsBeforeTheWire(t *testing.T) {
	var gotURL, gotVerb string
	hc := recorder(&gotURL, &gotVerb)
	if _, err := team.DeleteUser(context.Background(), hc, "", "dev@example.com"); err == nil {
		t.Fatal("DeleteUser with an empty developer id succeeded, want an error")
	}
	if gotURL != "" {
		t.Errorf("a request was sent (%q); the missing parameter must be caught before the wire", gotURL)
	}
}

func TestListUsers_fallsBackWhenServerDisablesPagination(t *testing.T) {
	var sizes []string
	hc := &http.Client{Transport: testkit.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		size := r.URL.Query().Get("pageSize")
		sizes = append(sizes, size)
		code := http.StatusOK
		body := `{"users":[{"email":"dev@example.com"}]}`
		if size != "-1" {
			code = http.StatusBadRequest
			body = `{"error":{"code":400,"message":"Pagination is not currently available. The page_size parameter must be set to -1.","status":"INVALID_ARGUMENT"}}`
		}
		return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	users, _, err := team.ListUsers(context.Background(), hc, "1234567890")
	if err != nil || len(users) != 1 || users[0].Email != "dev@example.com" {
		t.Fatalf("ListUsers = %v, %v", users, err)
	}
	if !slices.Equal(sizes, []string{"100", "-1"}) {
		t.Fatalf("page sizes = %v", sizes)
	}
}
