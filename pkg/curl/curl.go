package curl

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// PostRequest 发送POST请求
func PostRequest(tokenStr, url string, requestBody any) ([]byte, error) {
	return sendRequest(tokenStr, url, "POST", requestBody)
}

// DeleteRequest 发送DELETE请求
func DeleteRequest(tokenStr, url string, requestBody any) ([]byte, error) {
	return sendRequest(tokenStr, url, "DELETE", nil)
}

// PutRequest 发送PUT请求
func PutRequest(tokenStr, url string, requestBody any) ([]byte, error) {
	return sendRequest(tokenStr, url, "PUT", requestBody)
}

// GetRequest 发送GET请求，支持查询参数
func GetRequest(tokenStr, urls string, queryParams map[string]any) ([]byte, error) {
	if len(queryParams) > 0 {
		values := url.Values{}
		for key, value := range queryParams {
			values.Add(key, fmt.Sprintf("%v", value))
		}
		urls = urls + "?" + values.Encode()
	}
	return sendRequest(tokenStr, urls, "GET", nil)
}

func sendRequest(tokenStr, url, method string, requestBody any) ([]byte, error) {
	var (
		body []byte
		err  error
	)

	if requestBody != nil {
		body, err = json.Marshal(requestBody)
		if err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequest(method, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	if len(tokenStr) > 0 {
		req.Header.Set("Authorization", tokenStr)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	responseBuffer := new(bytes.Buffer)
	_, err = responseBuffer.ReadFrom(resp.Body)
	if err != nil {
		return nil, err
	}

	return responseBuffer.Bytes(), nil
}

type Curl struct {
	client  *http.Client
	headers map[string]string
}

func NewCurl() *Curl {
	return &Curl{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		headers: make(map[string]string),
	}
}

func (c *Curl) SetHeader(key, value string) {
	c.headers[key] = value
}

func (c *Curl) Get(url string, params map[string]string) ([]byte, error) {
	if len(params) > 0 {
		values := url.Values{}
		for key, value := range params {
			values.Add(key, value)
		}
		url = url + "?" + values.Encode()
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	for key, value := range c.headers {
		req.Header.Set(key, value)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

func (c *Curl) Post(url string, headers map[string]string, body []byte) ([]byte, error) {
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	for key, value := range c.headers {
		req.Header.Set(key, value)
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	if req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

func (c *Curl) PostJSON(url string, data interface{}) ([]byte, error) {
	body, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	c.SetHeader("Content-Type", "application/json")
	return c.Post(url, nil, body)
}
