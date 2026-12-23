package jwzx

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

const (
	student = "L000000001"
	table   = "课表"
	exams   = "考试"
	makeups = "补考"
)

func servePages(w http.ResponseWriter, r *http.Request) {
	switch r.RequestURI {
	case "/kebiao/kb_stu.php?xh=" + student:
		http.Redirect(w, r, "/timetable", http.StatusFound)
	case "/timetable", "/kebiao/kbgs_stu.php?xh=" + student:
		fmt.Fprint(w, table)
	case "/ksap/showKsap.php?type=stu&id=" + student:
		fmt.Fprint(w, exams)
	case "/ksap/ksapSearch.php?searchType=stuBk&key=" + student:
		fmt.Fprint(w, makeups)
	default:
		http.NotFound(w, r)
	}
}

func TestFetch(t *testing.T) {
	client, err := New("")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	server := httptest.NewServer(http.HandlerFunc(servePages))
	defer server.Close()
	client.base = server.URL
	for _, next := range []bool{false, true} {
		p, err := client.Fetch(t.Context(), student, next)
		if err != nil || p.Timetable != table || p.FetchedAt.IsZero() ||
			next && (p.Exams != "" || p.Makeups != "") || !next && (p.Exams != exams || p.Makeups != makeups) {
			t.Fatalf("页面不完整 next=%t: %+v %v", next, p, err)
		}
	}
}

func TestFetchRejectsFailedPage(t *testing.T) {
	client, err := New("")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	for _, badPath := range []string{"/ksap/showKsap.php", "/ksap/ksapSearch.php", "/timetable", "/kebiao/kbgs_stu.php"} {
		t.Run(badPath, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == badPath {
					http.Error(w, "unavailable", 503)
					return
				}
				servePages(w, r)
			}))
			defer server.Close()
			client.base = server.URL
			pages, err := client.Fetch(t.Context(), student, badPath == "/kebiao/kbgs_stu.php")
			if err == nil || pages.Timetable != "" || pages.Exams != "" || pages.Makeups != "" {
				t.Fatal("返回了部分页面")
			}
		})
	}
}

func TestProxyConfiguration(t *testing.T) {
	for _, proxy := range []string{"", "socks5://127.0.0.1:1080", "socks5://user:pass@proxy.example:1080"} {
		client, err := New(proxy)
		if err != nil {
			t.Fatal(err)
		}
		transport := client.http.Transport.(*http.Transport)
		if proxy == "" {
			if transport.Proxy != nil {
				t.Fatal("expected direct connection")
			}
		} else if u, err := transport.Proxy(nil); err != nil || u.String() != proxy {
			t.Fatal("proxy URL changed")
		}
	}
	if _, err := New("socks5://"); err == nil {
		t.Fatal("invalid proxy accepted")
	}
}
