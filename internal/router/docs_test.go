package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cqupt-kebiao-go/frontend"
	"cqupt-kebiao-go/internal/config"
)

func getPage(t *testing.T, router http.Handler, path string, want int) string {
	t.Helper()
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	if w.Code != want {
		t.Fatalf("%s 返回 %d，预期 %d", path, w.Code, want)
	}
	return w.Body.String()
}

func TestDocsDisabledByDefault(t *testing.T) {
	router := testRouter(t, config.Config{}, frontend.Handler())
	getPage(t, router, "/docs", 404)
	getPage(t, router, "/openapi.json", 404)
	getPage(t, router, "/", 200)
	getPage(t, router, "/api/curriculum/adjustments", 200)
}

// 业务路由变更时，确保在线接口文档同步更新。
func TestEmbeddedDocs(t *testing.T) {
	router := testRouter(t, config.Config{DocsEnabled: true}, frontend.Handler())
	if !strings.Contains(getPage(t, router, "/docs", 200), "swagger-ui") || !strings.Contains(getPage(t, router, "/", 200), "没课约") {
		t.Fatal("内嵌资源缺失")
	}
	var spec struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal([]byte(getPage(t, router, "/openapi.json", 200)), &spec); err != nil {
		t.Fatal(err)
	}
	for _, route := range router.Routes() {
		if !strings.HasPrefix(route.Path, "/api/") {
			continue
		}
		path := strings.ReplaceAll(route.Path, ":student_id", "{student_id}")
		method := strings.ToLower(route.Method)
		if spec.Paths[path][method] == nil {
			t.Errorf("缺少 %s %s 的接口文档", route.Method, path)
		}
		delete(spec.Paths[path], method)
	}
	for path, methods := range spec.Paths {
		for method := range methods {
			t.Errorf("文档中的 %s %s 未注册", method, path)
		}
	}
}
