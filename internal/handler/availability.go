package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"cqupt-kebiao-go/internal/dto"
	"cqupt-kebiao-go/internal/schedule"
)

// Availability 在发起任何查询前校验整份名单。人数上限按去重前的学号数计算。
func (h *Handler) Availability(c *gin.Context) {
	var query dto.AvailabilityRequest
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	if c.ShouldBindJSON(&query) != nil || len(query.StudentIDs) == 0 || len(query.StudentIDs) > 100 {
		fail(c, http.StatusBadRequest, "请提供日期和 1 至 100 个学号")
		return
	}
	monday, err := time.ParseInLocation(time.DateOnly, query.Monday, schedule.Shanghai)
	if err != nil || monday.Weekday() != time.Monday {
		fail(c, http.StatusBadRequest, "monday 必须是 YYYY-MM-DD 格式的周一日期")
		return
	}
	for i, raw := range query.StudentIDs {
		id := strings.ToUpper(strings.TrimSpace(raw))
		if !studentID.MatchString(id) {
			fail(c, http.StatusUnprocessableEntity, "名单中有无效学号")
			return
		}
		query.StudentIDs[i] = id
	}
	results, err := h.curriculum.Availability(c.Request.Context(), query.StudentIDs, monday)
	if err != nil {
		fail(c, http.StatusRequestTimeout, "查询已取消")
		return
	}
	c.JSON(http.StatusOK, dto.AvailabilityResponse{Monday: query.Monday, Results: results})
}
