// Package calendar 基于解析后的学期课表生成日历文件和每日课程总览。
package calendar

import (
	"bytes"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"cqupt-kebiao-go/internal/schedule"
)

var escape = strings.NewReplacer("\\", "\\\\", "\r\n", "\\n", "\r", "\\n", "\n", "\\n", ",", "\\,", ";", "\\;")

// ICS 为课表中的每个日程生成一个 iCalendar 事件，alarms 为提前提醒的分钟数。
// 按 RFC 5545 以字节为单位折行，同时保留完整的 UTF-8 字符。
func ICS(s *schedule.Schedule, alarms []int) []byte {
	var out bytes.Buffer
	line := func(text string) {
		for width := 75; len(text) > width; width = 74 {
			n := width
			for !utf8.RuneStart(text[n]) {
				n--
			}
			out.WriteString(text[:n] + "\r\n ")
			text = text[n:]
		}
		out.WriteString(text + "\r\n")
	}
	line("BEGIN:VCALENDAR")
	line("VERSION:2.0")
	line("PRODID:-//CQUPT//Course//CN")
	line("X-WR-CALNAME:重邮课表")
	line("X-WR-TIMEZONE:Asia/Shanghai")
	stamp := time.Now().UTC().Format("20060102T150405Z")
	for i, c := range s.Instances {
		date := strings.ReplaceAll(c.Date, "-", "")
		name := c.Course
		if c.Type != "常规" && c.Type != "考试" {
			name += " (" + c.Type + ")"
		}
		location := c.Location
		description := fmt.Sprintf("地点：%s\n教师: %s\n类型: %s\n节次: %v", location, c.Teacher, c.Type, c.Periods)
		switch c.Type {
		case "冲突":
			if c.Description != nil {
				description = strings.ReplaceAll(*c.Description, `\n`, "\n")
			}
		case "考试":
			room, seat, _ := strings.Cut(location, " ")
			description = fmt.Sprintf("地点：%s\n座位号: %s\n教师: %s\n类型: %s\n节次: %v", room, seat, c.Teacher, c.Type, c.Periods)
		default:
			location += " " + c.Teacher
		}
		line("BEGIN:VEVENT")
		line(fmt.Sprintf("UID:event_%d_%s@school", i, date))
		line("DTSTAMP:" + stamp)
		line("DTSTART;TZID=Asia/Shanghai:" + date + "T" + strings.ReplaceAll(c.StartTime, ":", "") + "00")
		line("DTEND;TZID=Asia/Shanghai:" + date + "T" + strings.ReplaceAll(c.EndTime, ":", "") + "00")
		line("SUMMARY:" + escape.Replace(name))
		line("LOCATION:" + escape.Replace(location))
		line("DESCRIPTION:" + escape.Replace(description))
		for _, minutes := range alarms {
			line("BEGIN:VALARM")
			line("ACTION:DISPLAY")
			line("DESCRIPTION:" + escape.Replace(name+" @ "+c.Location))
			line(fmt.Sprintf("TRIGGER:-PT%dM", minutes))
			line("END:VALARM")
		}
		line("END:VEVENT")
	}
	line("END:VCALENDAR")
	return out.Bytes()
}
