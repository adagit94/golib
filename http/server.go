package http

import (
	"bufio"
	"fmt"
	errs "github.com/adagit94/golib/errors"
	u "github.com/adagit94/golib/utils"
	"github.com/valyala/fasthttp"
	"io"
)

type origServer = *fasthttp.Server
type origCtx = *fasthttp.RequestCtx
type ReqHandler func(req *Req, res *Res, pathParams PathParams)
type QueryParams map[string][]string
type PubErr = errs.Err

type ServerConf struct {
	MaxReqBodySize int
	StreamReqBody  bool
}

func NewServer(conf ServerConf) *Server {
	return &Server{conf: &conf, router: NewRouter[ReqHandler]()}
}

type Server struct {
	conf   *ServerConf
	router IRouter[ReqHandler]
}

func (se *Server) Route(path string) IRoute[ReqHandler] {
	return se.router.Route(path)
}

func (se *Server) ListenAndServe(addr string) error {
	return se.prepServer().ListenAndServe(addr)
}

func (se *Server) ListenAndServeTLS(addr, certFile, keyFile string) error {
	return se.prepServer().ListenAndServeTLS(addr, certFile, keyFile)
}

func (se *Server) prepServer() origServer {
	return &fasthttp.Server{MaxRequestBodySize: se.conf.MaxReqBodySize, StreamRequestBody: se.conf.StreamReqBody, Handler: se.routeReq}
}

func (se *Server) routeReq(ctx origCtx) {
	req, res := &Req{ctx: ctx}, &Res{ctx: ctx}

	defer func() {
		if err := recover(); err != nil {
			se.handleRouteErr(res, err)
		}
	}()

	handler, params := se.router.Select(u.BytesToStringUnsafe(ctx.Path()), u.BytesToStringUnsafe(ctx.Method()))
	handler(req, res, params)
}

func (se *Server) handleRouteErr(res *Res, err any) {
	codeErr, ok := err.(PubErr)

	if ok {
		res.Json(codeErr.Code, codeErr)
	} else {
		res.InternalErr()
	}
}

type Req struct {
	ctx origCtx
}

func (req *Req) QueryParams() QueryParams {
	return u.ParseQueryStr(getQueryStr(req.ctx))
}

func (req *Req) Body() []byte {
	return req.ctx.Request.Body()
}

func (req *Req) ReadJson[T any](target *T) (*T, error) {
	return u.JsonParseStr(u.BytesToStringUnsafe(req.ctx.Request.Body()), target)
}

func (req *Req) BodyStream() io.Reader {
	return req.ctx.RequestBodyStream()
}

func (req *Req) CloseBodyStream() error {
	return req.ctx.Request.CloseBodyStream()
}

type Res struct {
	ctx origCtx
}

func (res *Res) Json(statusCode int, data any) {
	json, err := u.JsonStr(data)

	if err != nil {
		fmt.Println("Json: Serialization of data failed.")
		res.InternalErr()
		return
	}

	res.SetStatusCode(statusCode)
	res.SetContentType("application/json")
	res.ctx.Response.SetBodyString(json)
}

func (res *Res) JsonErr(statusCode int, message string) {
	res.Json(statusCode, &errs.Err{Code: statusCode, Message: message})
}

func (res *Res) InternalErr() {
	res.JsonErr(500, "Internal error.")
}

func (res *Res) SetHeader(key, val string) {
	res.ctx.Response.Header.Set(key, val)
}

func (res *Res) SetContentType(contentType string) {
	res.SetHeader("Content-Type", contentType)
}

func (res *Res) SetStatusCode(statusCode int) {
	res.ctx.Response.SetStatusCode(statusCode)
}

func (res *Res) SetBodyStreamWriter(writer func(w *bufio.Writer)) {
	res.ctx.Response.SetBodyStreamWriter(writer)
}

func (res *Res) CloseBodyStream() error {
	return res.ctx.Response.CloseBodyStream()
}
