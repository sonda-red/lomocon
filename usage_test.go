package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUsage(t *testing.T) {
	for _, tc := range []struct{ name, usage, finish, want string }{
		{"reported", `{"prompt_tokens":12,"completion_tokens":0,"other":"private"}`, "stop", `{"prompt_tokens":12,"completion_tokens":0}`},
		{"truncated", `{"prompt_tokens":4,"completion_tokens":9}`, "length", `{"prompt_tokens":4,"completion_tokens":9}`},
		{"unknown", `null`, "stop", ""},
		{"partial", `{"prompt_tokens":7}`, "stop", ""},
		{"negative", `{"prompt_tokens":-3,"completion_tokens":5}`, "stop", ""},
		{"malformed", `{"prompt_tokens":"1","completion_tokens":5}`, "stop", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, `{"choices":[{"message":{"content":"ready"},"finish_reason":"`+tc.finish+`"}],"usage":`+tc.usage+`}`)
			}))
			defer srv.Close()
			t.Setenv("CONSULT_BASE_URL", srv.URL)
			t.Setenv("CONSULT_MODEL", "test")
			t.Setenv("CONSULT_REQUEST_OPTIONS", "")
			t.Setenv("CONSULT_API_KEY", "")
			var out strings.Builder
			code := run([]string{"go.mod", "Question?"}, &out, io.Discard)
			var got map[string]json.RawMessage
			wantCode := 0
			if tc.finish == "length" {
				wantCode = 2
			}
			if json.Unmarshal([]byte(out.String()), &got) != nil || code != wantCode || string(got["usage"]) != tc.want || (code == 2 && got["answer"] != nil) {
				t.Fatalf("code=%d output=%s", code, out.String())
			}
		})
	}
}
