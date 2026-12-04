package gci

import (
	"errors"
	"strings"
)

// ValueType 值类型
type ValueType interface {
	~string | ~int | ~int64 | ~float64 | ~[]string | ~[]int | ~[]int64 | ~[]float64
}

// Font 定制文字使用的字体
type Font struct {
	Name string `json:"name"`          // 字体名称
	URL  string `json:"url,omitempty"` // 字体文件地址，可为空
}

// Text 定制文本
type Text struct {
	Label string `json:"label"`          // 标签
	Value any    `json:"value"`          // 值
	Font  *Font  `json:"font,omitempty"` // 字体
}

func NewText[T ValueType](label string, value T) (Text, error) {
	label = strings.TrimSpace(label)
	emptyLabel := label == ""
	emptyValue := false
	if str, ok := any(value).(string); ok {
		str = strings.TrimSpace(str)
		emptyValue = str == ""
		value = any(str).(T)
	}
	if emptyLabel && emptyValue {
		return Text{}, errors.New("gci: label and value are empty")
	}
	return Text{
		Label: label,
		Value: value,
	}, nil
}
