// Package jwzx 访问教务在线，负责并发控制、代理和页面抓取。
package jwzx

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"cqupt-kebiao-go/internal/schedule"
	"golang.org/x/sync/errgroup"
)

const (
	jwzxURL      = "https://jwzx.cqupt.edu.cn"
	maxPageBytes = 4 << 20
	maxRequests  = 12
)

var errRequest = errors.New("教务在线请求失败")

// Client 在多次教务请求间共享 HTTP 连接池与并发上限。
type Client struct {
	base  string
	http  *http.Client
	slots chan struct{}
}

// New 创建可复用的教务客户端。proxy 为空时直连，忽略系统代理。
func New(proxy string) (*Client, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	if proxy != "" {
		u, err := url.Parse(proxy)
		if err != nil || u.Hostname() == "" || (u.Scheme != "socks5" && u.Scheme != "socks5h" && u.Scheme != "http" && u.Scheme != "https") {
			return nil, errors.New("KEBIAO_REQUEST_PROXY 格式错误")
		}
		transport.Proxy = http.ProxyURL(u)
	}
	return &Client{
		base:  jwzxURL,
		http:  &http.Client{Transport: transport, Timeout: 10 * time.Second},
		slots: make(chan struct{}, maxRequests),
	}, nil
}

// Close 释放空闲连接，应在所有查课任务退出后调用。
func (j *Client) Close() { j.http.CloseIdleConnections() }

// get 在客户端共享的并发上限内读取单页，仅将非空且未超过大小限制的成功响应写入 dest。
func (j *Client) get(ctx context.Context, path string, dest *string) error {
	select {
	case j.slots <- struct{}{}:
		defer func() { <-j.slots }()
	case <-ctx.Done():
		return ctx.Err()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, j.base+path, nil)
	if err != nil {
		return errRequest
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/96.0.4664.110 Safari/537.36")
	resp, err := j.http.Do(req)
	if err != nil {
		return errRequest
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return errRequest
	}
	var html strings.Builder
	n, err := io.Copy(&html, io.LimitReader(resp.Body, maxPageBytes+1))
	if err != nil || n > maxPageBytes || strings.TrimSpace(html.String()) == "" {
		return errRequest
	}
	*dest = html.String()
	return nil
}

// Fetch 并发抓取本学期课表、考试和补考页，下学期只取公示页。
// 任一请求失败会取消其余请求并丢弃已取得的页面。
func (j *Client) Fetch(ctx context.Context, id string, next bool) (schedule.Pages, error) {
	var pages schedule.Pages
	g, ctx := errgroup.WithContext(ctx)
	id = url.QueryEscape(id)
	if next {
		g.Go(func() error { return j.get(ctx, "/kebiao/kbgs_stu.php?xh="+id, &pages.Timetable) })
	} else {
		g.Go(func() error { return j.get(ctx, "/kebiao/kb_stu.php?xh="+id, &pages.Timetable) })
		g.Go(func() error { return j.get(ctx, "/ksap/showKsap.php?type=stu&id="+id, &pages.Exams) })
		g.Go(func() error { return j.get(ctx, "/ksap/ksapSearch.php?searchType=stuBk&key="+id, &pages.Makeups) })
	}
	if err := g.Wait(); err != nil {
		return schedule.Pages{}, err
	}
	pages.FetchedAt = time.Now().UTC()
	return pages, nil
}
