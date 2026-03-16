package handler

import (
	"gitee.com/dn-jinmin/tlog"
	"github.com/gin-gonic/gin"
)

type cause interface {
	Cause() error
}

func ErrorHandler(ctx *gin.Context, err error) (int, error) {
	var e error
	if ce, ok := err.(cause); ok {
		e = ce.Cause()
		tlog.ErrorCtx(ctx.Request.Context(), "err", err.Error())
	} else {
		e = err
		tlog.ErrorCtx(ctx.Request.Context(), "err", err.Error())
	}
	return 500, e
}

type Response struct {
	Code  int         `json:"code"`
	Data  interface{} `json:"data"`
	Error string      `json:"error,omitempty"`
	Count int64       `json:"count,omitempty"`
}

func Success(data interface{}) Response {
	return Response{
		Code: 0,
		Data: data,
	}
}

func SuccessWithTotal(data interface{}, count int64) Response {
	return Response{
		Code:  0,
		Data:  data,
		Count: count,
	}
}

func Error(err error) Response {
	return Response{
		Code:  -1,
		Error: err.Error(),
	}
}

func ErrorString(msg string) Response {
	return Response{
		Code:  -1,
		Error: msg,
	}
}
