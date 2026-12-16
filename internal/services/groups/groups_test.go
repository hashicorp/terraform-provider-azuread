// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package groups

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-sdk/microsoft-graph/common-types/beta"
	memberBeta "github.com/hashicorp/go-azure-sdk/microsoft-graph/groups/beta/member"
	"github.com/hashicorp/go-azure-sdk/sdk/environments"
)

func TestGroupGetMember(t *testing.T) {
	const memberID = "11111111-1111-1111-1111-111111111111"
	const groupID = "22222222-2222-2222-2222-222222222222"
	memberJSON := fmt.Sprintf(`{"@odata.type":"#microsoft.graph.user","id":%q}`, memberID)
	tests := []struct {
		name           string
		status         int
		fallbackStatus int
		body           string
		secondPage     bool
		wantMember     bool
		wantError      bool
		wantCalls      int
	}{
		{name: "filtered member", status: 200, body: `{"value":[` + memberJSON + `]}`, wantMember: true, wantCalls: 1},
		{name: "filtered empty", status: 200, body: `{"value":[]}`, wantCalls: 1},
		{name: "not found", status: 404, wantCalls: 1},
		{name: "unauthorized", status: 401, wantError: true, wantCalls: 1},
		{name: "forbidden then member", status: 403, fallbackStatus: 200, body: `{"value":[` + memberJSON + `]}`, wantMember: true, wantCalls: 2},
		{name: "forbidden then absent", status: 403, fallbackStatus: 200, body: `{"value":[]}`, wantCalls: 2},
		{name: "forbidden then error", status: 403, fallbackStatus: 403, wantError: true, wantCalls: 2},
		{name: "forbidden then second page member", status: 403, fallbackStatus: 200, body: `{"value":[` + memberJSON + `]}`, secondPage: true, wantMember: true, wantCalls: 3},
		{name: "forbidden then second page empty", status: 403, fallbackStatus: 200, body: `{"value":[]}`, secondPage: true, wantCalls: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			var server *httptest.Server
			server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.Header().Set("Content-Type", "application/json")
				if r.Method != http.MethodGet {
					t.Errorf("unexpected method: %s", r.Method)
				}
				if calls == 1 {
					if got := r.URL.Query().Get("$filter"); got != "id eq '"+memberID+"'" {
						t.Errorf("unexpected filter: %q", got)
					}
					w.WriteHeader(tt.status)
					if tt.status != 200 {
						fmt.Fprint(w, `{"error":{"code":"Authorization_RequestDenied","message":"original lookup error"}}`)
						return
					}
					fmt.Fprint(w, tt.body)
					return
				}
				if r.URL.Query().Get("$filter") != "" {
					t.Error("fallback must not use a filter")
				}
				if calls == 2 {
					if got := r.URL.Query().Get("$select"); got != "id" {
						t.Errorf("unexpected select: %q", got)
					}
					w.WriteHeader(tt.fallbackStatus)
					if tt.fallbackStatus != 200 {
						fmt.Fprint(w, `{"error":{"code":"Authorization_RequestDenied","message":"fallback error"}}`)
						return
					}
					if tt.secondPage {
						fmt.Fprintf(w, `{"value":[],"@odata.nextLink":%q}`, server.URL+"/beta/groups/"+groupID+"/members?$skiptoken=next")
						return
					}
				}
				fmt.Fprint(w, tt.body)
			}))
			defer server.Close()
			client, err := memberBeta.NewMemberClientWithBaseURI(environments.NewApiEndpoint("MicrosoftGraph", server.URL, nil))
			if err != nil {
				t.Fatal(err)
			}
			client.Client.Client.DisableRetries = true
			client.Client.EnableRetries = false
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			got, err := groupGetMember(ctx, client, beta.NewGroupIdMemberID(groupID, memberID))
			if tt.wantError {
				if err == nil || !strings.Contains(err.Error(), "original lookup error") || strings.Contains(err.Error(), "fallback error") {
					t.Fatalf("expected original error, got %v", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if (got != nil) != tt.wantMember {
				t.Fatalf("member present=%t, want %t", got != nil, tt.wantMember)
			}
			if got != nil && ((*got).DirectoryObject().Id == nil || *(*got).DirectoryObject().Id != memberID) {
				t.Fatalf("unexpected member: %#v", got)
			}
			if calls != tt.wantCalls {
				t.Errorf("requests=%d, want %d", calls, tt.wantCalls)
			}
		})
	}
}
