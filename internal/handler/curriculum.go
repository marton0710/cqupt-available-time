// Package handler 负责 HTTP 参数校验、错误映射和响应格式。
package handler

import (
	"errors"
	"io/fs"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"cqupt-kebiao-go/internal/calendar"
	"cqupt-kebiao-go/internal/schedule"
	"cqupt-kebiao-go/internal/service"
)

// Handler 为个人课表和批量筛查共享同一个查课服务。
type Handler struct {
	curriculum *service.Curriculum
}

// New 注入已初始化的课表服务。
func New(curriculum *service.Curriculum) *Handler {
	return &Handler{curriculum: curriculum}
}

var studentID = regexp.MustCompile(`^[L0-9][0-9]{9}$`)

// fail 使用原课表接口的 detail 字段返回调用方可见的错误。
func fail(c *gin.Context, status int, detail string) {
	c.JSON(status, gin.H{"detail": detail})
}

// Adjustments 返回当前调休规则，区分配置文件不存在与配置无效。
func (h *Handler) Adjustments(c *gin.Context) {
	holidays, err := h.curriculum.Adjustments()
	switch {
	case errors.Is(err, fs.ErrNotExist):
		fail(c, http.StatusNotFound, "调休配置文件不存在")
	case err != nil:
		fail(c, http.StatusInternalServerError, "调休配置文件无效或无法读取")
	default:
		c.JSON(http.StatusOK, holidays)
	}
}

// Schedule 返回指定学期的 JSON 课表。
func (h *Handler) Schedule(next bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if data := h.load(c, next, nil); data != nil {
			c.JSON(http.StatusOK, data)
		}
	}
}

// Overview 按上海本地时间返回当前、今天及明天的课程。
func (h *Handler) Overview(c *gin.Context) {
	if data := h.load(c, false, nil); data != nil {
		c.JSON(http.StatusOK, calendar.Overview(data, time.Now().In(schedule.Shanghai)))
	}
}

// Calendar 以附件形式返回指定学期的 ICS 日历。
func (h *Handler) Calendar(next bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var alarms []int
		data := h.load(c, next, &alarms)
		if data == nil {
			return
		}
		filename := data.StudentID + "_schedule"
		if next {
			filename += "_next"
		}
		c.Header("Content-Disposition", "attachment; filename="+filename+".ics")
		c.Data(http.StatusOK, "text/calendar; charset=utf-8", calendar.ICS(data, alarms))
	}
}

// load 按学号、学期开关、可选日历提醒的顺序校验请求，再查询课表。
// 返回 nil 时已写入错误响应。
func (h *Handler) load(c *gin.Context, next bool, alarms *[]int) *schedule.Schedule {
	id := strings.ToUpper(c.Param("student_id"))
	if !studentID.MatchString(id) {
		fail(c, http.StatusUnprocessableEntity, "学号应为 10 位数字或 L 加 9 位数字")
		return nil
	}
	if next && !h.curriculum.NextEnabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"enabled": false, "message": "下学期课表查询功能暂未开启"})
		return nil
	}
	if alarms != nil {
		for _, key := range []string{"first", "second"} {
			if raw, ok := c.GetQuery(key); ok {
				n, err := strconv.Atoi(raw)
				if err != nil {
					fail(c, http.StatusUnprocessableEntity, "提醒时间应为整数")
					return nil
				}
				*alarms = append(*alarms, n)
			}
		}
		if len(*alarms) == 2 && (*alarms)[0] <= (*alarms)[1] {
			fail(c, http.StatusBadRequest, "first 参数必须大于 second 参数")
			return nil
		}
	}
	data, err := h.curriculum.Get(c.Request.Context(), id, next)
	if err != nil {
		fail(c, http.StatusBadGateway, err.Error())
		return nil
	}
	if data == nil || data.StudentID != id {
		fail(c, http.StatusNotFound, "学生不存在")
		return nil
	}
	return data
}
