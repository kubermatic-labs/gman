/*
Copyright 2021 The Kubermatic Kubernetes Platform contributors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package glib

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	directoryv1 "google.golang.org/api/admin/directory/v1"
	"google.golang.org/api/option"
)

func TestListGroupsIgnoresSystemGroups(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.URL.Query().Get("pageToken") == "" {
			fmt.Fprint(w, `{"nextPageToken": "2", "groups": [
				{"name": "System", "email": "/namespaced-roster/l=61/user/dasher-dynamic-groups-systemgroups/dynamic_system_groups/abc"},
				{"name": "B", "email": "b@example.com"}
			]}`)
		} else {
			fmt.Fprint(w, `{"groups": [{"name": "A", "email": "a@example.com"}]}`)
		}
	}))
	defer server.Close()

	ctx := context.Background()

	srv, err := directoryv1.NewService(ctx, option.WithEndpoint(server.URL), option.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatalf("Failed to create service: %v", err)
	}

	groups, err := (&DirectoryService{Service: srv}).ListGroups(ctx)
	if err != nil {
		t.Fatalf("Failed to list groups: %v", err)
	}

	if len(groups) != 2 || groups[0].Email != "a@example.com" || groups[1].Email != "b@example.com" {
		t.Fatalf("Expected only a@example.com and b@example.com, got %d groups: %+v", len(groups), groups)
	}
}
