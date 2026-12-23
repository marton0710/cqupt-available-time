package router

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"cqupt-kebiao-go/internal/availability"
	"cqupt-kebiao-go/internal/config"
	"cqupt-kebiao-go/internal/handler"
	"cqupt-kebiao-go/internal/model"
	"cqupt-kebiao-go/internal/schedule"
	"cqupt-kebiao-go/internal/service"
)

// 用合成教务页面走完整的 HTTP 和服务层，隔离数据库与校内网络。
type fakeCache struct{}

func (fakeCache) Load(_ context.Context, id string, next bool) (model.CurriculumCache, error) {
	if id == "0000000000" {
		return model.CurriculumCache{}, errors.New("无法读取缓存")
	}
	term := 1
	if next {
		term = 2
	}
	page := fmt.Sprintf(`<div id="head"><li>2026-2027学年%d学期 &gt;&gt;%s测试同学</li></div>
        <div id="stuPanel"><table><tr><td>1-2节</td><td><div class="kbTd">A01<br>101-测试课程<br>地点：A101<br>1周<br>教师 必修 2学分</div></td></tr></table></div>`, term, id)
	now := time.Now()
	return model.CurriculumCache{Timetable: page, Next: page, Exams: `<div id="head">2026-2027学年1学期</div>`,
		Makeups: "没有找到该学号补考安排信息", FetchedAt: now, NextAt: now, ExamsAt: now, MakeupsAt: now}, nil
}

func (fakeCache) Save(context.Context, *schedule.Schedule, schedule.Pages, bool) error {
	panic("只应读取测试缓存")
}

func testRouter(t *testing.T, cfg config.Config, web http.Handler) *gin.Engine {
	t.Helper()
	cfg.MaxAge = time.Hour
	svc := service.NewCurriculum(fakeCache{}, nil, cfg)
	t.Cleanup(svc.Close)
	return New(handler.New(svc), web, cfg.DocsEnabled)
}

func request(t *testing.T, router http.Handler, path, body string, want int) *httptest.ResponseRecorder {
	t.Helper()
	method := "GET"
	if body != "" {
		method = "POST"
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(method, "/api/"+path, strings.NewReader(body)))
	if w.Code != want || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("%s 得到 %d %s", path, w.Code, w.Body.String())
	}
	return w
}

func TestCurriculum(t *testing.T) {
	cfg := config.Config{Options: schedule.Options{
		NextMonday: time.Now(), Holidays: map[string]schedule.Holiday{"测试": {Suspend: []string{"2026-09-09"}}},
	}}
	router := testRouter(t, cfg, http.NotFoundHandler())
	const base = "curriculum/l000000001/"
	for _, tc := range []struct {
		path     string
		code     int
		contains string
	}{
		{base + "curriculum.json", 200, `"student_id":"L000000001"`},
		{base + "curriculum-next.json", 200, `"semester":"2"`},
		{base + "overview", 200, `"tomorrowCourses"`},
		{"curriculum/adjustments", 200, "2026-09-09"},
		{base + "curriculum.ics?first=30&second=10", 200, "TRIGGER:-PT10M"},
		{base + "curriculum-next.ics", 200, "BEGIN:VCALENDAR"},
		{base + "curriculum.ics?first=5&second=5", 400, "first"},
		{base + "curriculum.ics?second=oops", 422, "整数"},
		{"curriculum/abc/curriculum.json", 422, "学号"},
		{"curriculum/0000000000/curriculum.json", 502, "课表缓存读取失败"},
	} {
		w := request(t, router, tc.path, "", tc.code)
		if !strings.Contains(w.Body.String(), tc.contains) {
			t.Errorf("%s 缺少 %q", tc.path, tc.contains)
		}
		if tc.code == 200 && strings.Contains(tc.path, ".ics") && !strings.Contains(w.Header().Get("Content-Disposition"), "L000000001_schedule") {
			t.Errorf("日历缺少文件名")
		}
	}
	disabled := testRouter(t, config.Config{}, http.NotFoundHandler())
	request(t, disabled, "curriculum/abc/curriculum-next.json", "", 422)
	for _, suffix := range []string{".json", ".ics", ".ics?first=oops"} {
		w := request(t, disabled, base+"curriculum-next"+suffix, "", 503)
		if !strings.Contains(w.Body.String(), `"enabled":false`) {
			t.Error("功能开关返回格式异常")
		}
	}
}

func TestAvailability(t *testing.T) {
	router := testRouter(t, config.Config{}, http.NotFoundHandler())
	w := request(t, router, "availability", `{"student_ids":["l000000001","0000000000","L000000001"],"monday":"2026-09-07"}`, 200)
	var body struct {
		Results []availability.Result `json:"results"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	r := body.Results
	if len(r) != 2 || r[0].ID != "L000000001" || len(r[0].Busy[0]) != 2 || r[1].Error == "" {
		t.Fatalf("批量学号去重、失败隔离或占用节次有误 %s", w.Body)
	}
	if strings.Contains(w.Body.String(), "测试") {
		t.Fatal("批量接口不应返回姓名或课程")
	}
	request(t, router, "availability", `{"student_ids":["123"],"monday":"2026-09-07"}`, 422)
	request(t, router, "availability", `{"student_ids":["0000000001"],"monday":"2026-09-08"}`, 400)
	request(t, router, "availability", `{"student_ids":[]}`, 400)
	body101 := `{"student_ids":[` + strings.Repeat(`"0000000001",`, 100) + `"0000000001"],"monday":"2026-09-07"}`
	request(t, router, "availability", body101, 400)
}

func TestCanceledAvailability(t *testing.T) {
	router := testRouter(t, config.Config{}, http.NotFoundHandler())
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	body := strings.NewReader(`{"student_ids":["0000000001"],"monday":"2026-09-07"}`)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/availability", body))
	if w.Code != http.StatusRequestTimeout || w.Body.String() != `{"detail":"查询已取消"}` {
		t.Fatalf("已取消的查询返回 %d %s", w.Code, w.Body)
	}
}
