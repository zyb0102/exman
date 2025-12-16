package utils

import (
	"github.com/google/uuid"
)

// GenerateUUID 生成一个新的UUID字符串
func GenerateUUID() string {
	return uuid.New().String()
}

// IsValidUUID 检查给定的字符串是否是有效的UUID
func IsValidUUID(u string) bool {
	_, err := uuid.Parse(u)
	return err == nil
}
