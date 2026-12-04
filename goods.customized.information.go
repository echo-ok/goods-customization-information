package gci

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/goccy/go-json"
	"gopkg.in/guregu/null.v4"
)

type Type string

const (
	UnknownType   Type = "unknown"   // 未知
	TextType      Type = "text"      // 仅文字
	ImageType     Type = "image"     // 仅图片
	TextImageType Type = "textImage" // 文字和图片
)

func (t Type) IsValid() bool {
	return t == TextType || t == ImageType || t == TextImageType || t == UnknownType
}

// Archive 定制文件压缩包及其下载结果
type Archive struct {
	Filename string `json:"filename"` // 文件名
	Base64   string `json:"base64"`   // 压缩包 Base64 编码
	Error    string `json:"error"`    // 下载失败原因
}

type GoodsCustomizedInformation struct {
	Key      string      `json:"key"`      // 定制信息唯一标识
	RawData  null.String `json:"raw_data"` // 原始数据
	Surfaces []Surface   `json:"surfaces"` // 定制面
	Archives []Archive   `json:"archives"` // 定制文件压缩包
}

func NewGoodsCustomizedInformation(key string) GoodsCustomizedInformation {
	return GoodsCustomizedInformation{
		Key:      key,
		RawData:  null.NewString("", false),
		Surfaces: make([]Surface, 0),
		Archives: make([]Archive, 0),
	}
}

func (gci *GoodsCustomizedInformation) Reset() *GoodsCustomizedInformation {
	gci.RawData = null.NewString("", false)
	gci.Surfaces = make([]Surface, 0)
	gci.Archives = make([]Archive, 0)
	return gci
}

// Build 构建定制信息
func (gci *GoodsCustomizedInformation) Build(materials ...Material) error {
	if len(materials) == 0 {
		return fmt.Errorf("materials is empty")
	}

	gci.Reset()
	rawData := make([]map[string]any, len(materials))
	for i, material := range materials {
		if err := material.validate(); err != nil {
			return err
		}

		rawData[i] = map[string]any{
			"preview_image": material.PreviewImage,
			"texts":         material.Texts,
			"images":        material.Images,
		}
		region := NewRegion()
		for _, lineStr := range material.Texts {
			lineStr = strings.TrimSpace(lineStr)
			if label, value, ok := strings.Cut(lineStr, ":"); ok {
				text, err := NewText(label, value)
				if err != nil {
					return err
				}
				region.AddText(text)
			}
		}
		for _, img := range material.Images {
			image, err := NewImage(img, false)
			if err != nil {
				return err
			}
			region.AddImage(image)
		}
		surface := NewSurface(material.Name)
		if material.PreviewImage != "" {
			image, err := NewImage(material.PreviewImage, false)
			if err != nil {
				return err
			}
			surface.SetPreviewImage(image)
		}
		surface.AddRegion(region)
		gci.AddSurface(surface)
	}
	gci.SetRawData(rawData)

	return nil
}

func toString(value any) string {
	switch val := value.(type) {
	case []byte:
		return string(val)
	case string:
		return val
	case nil:
		return ""
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Invalid:
		return ""
	case reflect.Bool:
		return strconv.FormatBool(v.Bool())
	case reflect.String:
		return v.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(v.Uint(), 10)
	case reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'f', -1, 64)
	case reflect.Float32:
		return strconv.FormatFloat(v.Float(), 'f', -1, 32)
	case reflect.Ptr, reflect.Struct, reflect.Map, reflect.Slice, reflect.Array:
		if b, err := json.Marshal(v.Interface()); err == nil {
			return string(b)
		} else {
			return ""
		}
	default:
		return fmt.Sprintf("%v", value)
	}
}

func (gci *GoodsCustomizedInformation) SetRawData(data any) *GoodsCustomizedInformation {
	str := toString(data)
	if str == "" {
		gci.RawData = null.String{}
	} else {
		gci.RawData = null.StringFrom(str)
	}
	return gci
}

func (gci *GoodsCustomizedInformation) AddSurface(surface Surface) *GoodsCustomizedInformation {
	gci.Surfaces = append(gci.Surfaces, surface)
	return gci
}

func (gci *GoodsCustomizedInformation) String() string {
	b, err := json.Marshal(gci)
	if err != nil {
		return ""
	}
	return string(b)
}
