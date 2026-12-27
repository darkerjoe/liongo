// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: authz admin route coverage
// +----------------------------------------------------------------------
package admin

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAdminHandlerRouteCoverage(t *testing.T) {
	handler := New(&fakeStore{})
	cases := []struct {
		method string
		path   string
		body   string
		want   int
	}{
		{http.MethodGet, "/roles", "", http.StatusBadRequest},
		{http.MethodGet, "/roles?tenant_id=t1", "", http.StatusOK},
		{http.MethodPost, "/roles", `{"tenant_id":"t1","code":"admin","name":"Admin"}`, http.StatusCreated},
		{http.MethodPost, "/roles", `{"tenant_id":"t1"}`, http.StatusBadRequest},
		{http.MethodPut, "/roles", `{"tenant_id":"t1","code":"admin","name":"Admin2"}`, http.StatusOK},
		{http.MethodPut, "/roles", `{"tenant_id":""}`, http.StatusBadRequest},
		{http.MethodDelete, "/roles?tenant_id=t1", "", http.StatusBadRequest},
		{http.MethodDelete, "/roles?tenant_id=t1&code=admin", "", http.StatusOK},
		{http.MethodGet, "/permissions?tenant_id=t1", "", http.StatusOK},
		{http.MethodPost, "/permissions", `{"tenant_id":"t1","resource_type":"task","action":"read"}`, http.StatusCreated},
		{http.MethodPost, "/permissions", `{"tenant_id":"t1"}`, http.StatusBadRequest},
		{http.MethodPut, "/permissions", `{"id":1,"tenant_id":"t1","resource_type":"task","action":"read"}`, http.StatusOK},
		{http.MethodPut, "/permissions", `{"id":0}`, http.StatusBadRequest},
		{http.MethodDelete, "/permissions?tenant_id=t1", "", http.StatusBadRequest},
		{http.MethodDelete, "/permissions?tenant_id=t1&id=1", "", http.StatusOK},
		{http.MethodGet, "/grants?tenant_id=t1", "", http.StatusOK},
		{http.MethodPost, "/grants", `{"tenant_id":"t1","subject_id":"u1","resource_id":"r1","action":"read"}`, http.StatusCreated},
		{http.MethodPost, "/grants", `{"tenant_id":"t1"}`, http.StatusBadRequest},
		{http.MethodDelete, "/grants?tenant_id=t1", "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/assignments?tenant_id=t1", "", http.StatusOK},
		{http.MethodPost, "/assignments", `{"tenant_id":"t1","subject_id":"u1","role_id":1}`, http.StatusCreated},
		{http.MethodPost, "/assignments", `{"tenant_id":"t1"}`, http.StatusBadRequest},
		{http.MethodGet, "/audit?tenant_id=t1&limit=10", "", http.StatusOK},
		{http.MethodGet, "/audit?tenant_id=t1&limit=bad", "", http.StatusBadRequest},
		{http.MethodPost, "/audit", "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/inheritance?tenant_id=t1", "", http.StatusOK},
		{http.MethodPost, "/inheritance", `{"tenant_id":"t1","parent_role_id":1,"child_role_id":2}`, http.StatusCreated},
		{http.MethodPost, "/inheritance", `{"tenant_id":"t1"}`, http.StatusBadRequest},
		{http.MethodDelete, "/inheritance?tenant_id=t1&parent_role_id=1&child_role_id=2", "", http.StatusOK},
		{http.MethodDelete, "/inheritance?tenant_id=t1&parent_role_id=bad&child_role_id=2", "", http.StatusBadRequest},
		{http.MethodDelete, "/inheritance?tenant_id=t1&parent_role_id=1&child_role_id=bad", "", http.StatusBadRequest},
		{http.MethodGet, "/unknown", "", http.StatusNotFound},
		{http.MethodPost, "/roles", `{"unknown":true}`, http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			var body *bytes.Buffer
			if tc.body != "" {
				body = bytes.NewBufferString(tc.body)
			} else {
				body = bytes.NewBuffer(nil)
			}
			request := httptest.NewRequest(tc.method, tc.path, body)
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)
			if recorder.Code != tc.want {
				t.Fatalf("status = %d, want %d, body=%s", recorder.Code, tc.want, recorder.Body.String())
			}
		})
	}
}

func TestAdminHandlerUnconfigured(t *testing.T) {
	recorder := httptest.NewRecorder()
	(&Handler{}).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/roles", nil))
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d", recorder.Code)
	}
}
