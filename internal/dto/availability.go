// Package dto 定义 HTTP 请求和响应中专用的数据结构。
package dto

import "cqupt-kebiao-go/internal/availability"

// AvailabilityRequest 只接收周一日期和学号，姓名与班级留在浏览器中。
type AvailabilityRequest struct {
	Monday     string   `json:"monday"`
	StudentIDs []string `json:"student_ids"`
}

// AvailabilityResponse 按学号首次出现顺序返回结果，查询失败项保留错误信息。
type AvailabilityResponse struct {
	Monday  string                `json:"monday"`
	Results []availability.Result `json:"results"`
}
