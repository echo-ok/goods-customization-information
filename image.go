package gci

import (
	stdbase64 "encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"gopkg.in/guregu/null.v4"
)

// Image 定制图片
type Image struct {
	Label      null.String `json:"label"`      // 标签
	RawUrl     string      `json:"raw_url"`    // 图片原始地址
	Url        null.String `json:"url"`        // 图片地址
	Base64     null.String `json:"base64"`     // 图片 base64 编码
	Redownload bool        `json:"redownload"` // 是否需要下载
	Valid      bool        `json:"valid"`      // 是否有效
	Error      null.String `json:"error"`      // 错误信息
}

func NewImage(rawUrl string, redownload bool) (Image, error) {
	rawUrl = strings.TrimSpace(rawUrl)
	if rawUrl == "" {
		return Image{}, errors.New("gci: rawUrl is empty")
	}
	img := Image{Redownload: false, RawUrl: rawUrl}
	img.SetRedownload(redownload)
	return img, nil
}

func (img *Image) SetRedownload(b bool) *Image {
	if img == nil {
		return img
	}
	img.Redownload = b
	if !b {
		img.Url = null.StringFrom(img.RawUrl)
		img.Valid = true
	}
	return img
}

func (img *Image) SetUrl(url string) *Image {
	img.Url = null.StringFrom(url)
	img.SetError(nil)
	return img
}

func (img *Image) SetBase64(base64 string) *Image {
	if img == nil {
		return img
	}
	base64 = strings.TrimSpace(base64)
	if base64 == "" {
		img.Base64 = null.NewString("", false)
		return img.SetError(nil)
	}

	parsedURL, err := url.ParseRequestURI(base64)
	if err == nil && (parsedURL.Scheme == "http" || parsedURL.Scheme == "https") && parsedURL.Host != "" {
		response, requestErr := http.Get(base64)
		if requestErr != nil {
			img.Base64 = null.NewString("", false)
			return img.SetError(requestErr)
		}
		defer func(Body io.ReadCloser) {
			_ = Body.Close()
		}(response.Body)
		if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
			img.Base64 = null.NewString("", false)
			return img.SetError(response.Status)
		}

		data, readErr := io.ReadAll(response.Body)
		if readErr != nil {
			img.Base64 = null.NewString("", false)
			return img.SetError(readErr)
		}
		base64 = stdbase64.StdEncoding.EncodeToString(data)
	}

	img.Base64 = null.StringFrom(base64)
	img.SetError(nil)
	return img
}

func (img *Image) SetError(msg any) *Image {
	str := toString(msg)
	if str == "" {
		img.Error = null.NewString("", false)
	} else {
		img.Error = null.StringFrom(str)
	}
	img.Valid = !img.Error.Valid
	return img
}
