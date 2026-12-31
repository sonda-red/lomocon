package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestCLI(t *testing.T) {
	for _, tc := range []struct {
		name, reply string
		flags       []string
		code        int
		status      string
		calls       int32
	}{
		{"portable", `{"choices":[{"message":{"content":"ready"},"finish_reason":"stop"}]}`, []string{"--section", "Keep"}, 0, "OK", 1},
		{"missing validation", `{"choices":[{"message":{"content":"ready"},"finish_reason":"stop"}]}`, []string{"--require", "missing"}, 2, "INCOMPLETE", 1},
		{"incomplete", `{"choices":[{"message":{"content":"partial"},"finish_reason":"length"}]}`, nil, 2, "INCOMPLETE", 1},
		{"missing section", "", []string{"--section", "Missing"}, 1, "ERROR", 0},
		{"deadline while reading body", "stall", []string{"--seconds", "0.1"}, 124, "TIMED_OUT", 1},
		{"HTTP failure without retry", "http error", nil, 1, "ERROR", 1},
		{"unexpected tool call", `{"choices":[{"message":{"content":"ready","tool_calls":[{"id":"call_1"}]},"finish_reason":"stop"}]}`, nil, 2, "INCOMPLETE", 1},
		{"unexpected legacy action", `{"choices":[{"finish_reason":"stop","message":{"content":"ready","function_call":{"name":"test","arguments":"{}"}}}]}`, nil, 2, "INCOMPLETE", 1},
		{"malformed JSON", `{"choices":[`, nil, 1, "ERROR", 1},
		{"redirect is not followed", "redirect", nil, 1, "ERROR", 1},
		{"oversized response", "oversized", nil, 1, "ERROR", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Method != "POST" || r.URL.Path != "/custom/chat/completions" || r.Header.Get("Authorization") != "Bearer test-token" {
					t.Error("incorrect request routing or auth")
				}
				var data map[string]json.RawMessage
				if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
					t.Error(err)
				}
				if string(data["model"]) != `"arbitrary/model"` || data["tools"] != nil {
					t.Error("model mismatch or tools exposed")
				}
				if tc.name == "portable" && (string(data["chat_template_kwargs"]) != `{"enable_thinking":false}` || strings.Contains(string(data["messages"]), "omit me") || !strings.Contains(string(data["messages"]), "Keep this too") || !strings.Contains(string(data["messages"]), "After fence")) {
					t.Error("options or section isolation failed")
				}
				if tc.name != "portable" && data["chat_template_kwargs"] != nil {
					t.Error("vendor option sent by default")
				}
				switch tc.reply {
				case "stall":
					w.WriteHeader(200)
					w.(http.Flusher).Flush()
					<-r.Context().Done()
				case "http error":
					http.Error(w, "hidden upstream response", 503)
				case "redirect":
					http.Redirect(w, r, "/unexpected-destination", http.StatusTemporaryRedirect)
				case "oversized":
					io.WriteString(w, strings.Repeat("x", (1<<20)+1))
				default:
					io.WriteString(w, tc.reply)
				}
			}))
			defer s.Close()
			t.Setenv("CONSULT_BASE_URL", s.URL+"/custom/")
			t.Setenv("CONSULT_MODEL", "arbitrary/model")
			t.Setenv("CONSULT_API_KEY", "test-token")
			t.Setenv("CONSULT_REQUEST_OPTIONS", "")
			if tc.name == "portable" {
				t.Setenv("CONSULT_REQUEST_OPTIONS", `{"chat_template_kwargs":{"enable_thinking":false}}`)
			}
			f := filepath.Join(t.TempDir(), "note.md")
			if err := os.WriteFile(f, []byte("# Keep\nUse this\n## Detail\nKeep this too\n```markdown\n# Not a real heading\n```\nAfter fence\n# Drop\nomit me\n"), 0600); err != nil {
				t.Fatal(err)
			}
			var out strings.Builder
			start := time.Now()
			code := run(append([]string{f, "Question?"}, tc.flags...), &out, io.Discard)
			if tc.reply == "stall" && time.Since(start) > time.Second {
				t.Error("deadline was not enforced")
			}
			var result map[string]any
			err := json.Unmarshal([]byte(out.String()), &result)
			if code != tc.code || err != nil || result["status"] != tc.status || calls.Load() != tc.calls || strings.Contains(out.String(), "hidden upstream response") {
				t.Fatalf("code=%d calls=%d output=%s", code, calls.Load(), out.String())
			}
		})
	}
}
