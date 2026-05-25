package service

import (
	"fmt"
	"log"
	"time"
)

type SMSService struct {
	enabled bool
}

func NewSMSService() *SMSService {
	return &SMSService{
		enabled: true,
	}
}

func (s *SMSService) SendDispatchNotification(rangerName, rangerPhone, diseaseType, severity, location string) error {
	if !s.enabled {
		log.Printf("[SMS模拟] 跳过发送短信 - 已禁用")
		return nil
	}

	message := fmt.Sprintf(
		"【林业局派单通知】%s您好，您负责的林区发现%s（严重程度：%s级），位置：%s，请尽快前往处理。",
		rangerName,
		diseaseType,
		severity,
		location,
	)

	log.Printf("========================================")
	log.Printf("[SMS模拟] 发送短信到: %s (%s)", rangerPhone, rangerName)
	log.Printf("[SMS模拟] 内容: %s", message)
	log.Printf("[SMS模拟] 时间: %s", time.Now().Format("2006-01-02 15:04:05"))
	log.Printf("========================================")

	return nil
}

func (s *SMSService) SendTestMessage(phone, content string) error {
	log.Printf("[SMS模拟] 测试短信 -> %s: %s", phone, content)
	return nil
}
