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
type ReqHandler func(ctx *Ctx, pathParams PathParams)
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
	req := &Ctx{original: ctx}

	defer func() {
		if err := recover(); err != nil {
			se.handleRouteErr(req, err)
		}
	}()

	handler, params := se.router.Select(u.BytesToStringUnsafe(ctx.Path()), u.BytesToStringUnsafe(ctx.Method()))
	handler(req, params)
}

func (se *Server) handleRouteErr(ctx *Ctx, err any) {
	codeErr, ok := err.(PubErr)

	if ok {
		ctx.SendJson(codeErr.Code, codeErr)
	} else {
		ctx.SendInternalErrJson()
	}
}

type Ctx struct {
	original origCtx
}

func (ctx *Ctx) ExtractQueryParams() QueryParams {
	return u.ParseQueryStr(getQueryStr(ctx.original))
}

func (ctx *Ctx) GetReqBody() []byte {
	return ctx.original.Request.Body()
}

func (ctx *Ctx) GetReqBodyStream() io.Reader {
	return ctx.original.RequestBodyStream()
}

func (ctx *Ctx) CloseReqBodyStream() error {
	return ctx.original.Request.CloseBodyStream()
}

func (ctx *Ctx) ReadJson[T any](target *T) (*T, error) {
	return u.JsonParseStr(u.BytesToStringUnsafe(ctx.original.Request.Body()), target)
}

func (ctx *Ctx) SendJson(statusCode int, data any) {
	json, err := u.JsonStr(data)

	if err != nil {
		fmt.Println("SendJson: Serialization of data failed.")
		ctx.SendInternalErrJson()
		return
	}

	ctx.SetResStatusCode(statusCode)
	ctx.SetResContentType("application/json")
	ctx.original.Response.SetBodyString(json)
}

func (ctx *Ctx) SendErrJson(statusCode int, message string) {
	ctx.SendJson(statusCode, &errs.Err{Code: statusCode, Message: message})
}

func (ctx *Ctx) SendInternalErrJson() {
	ctx.SendErrJson(500, "Internal error.")
}

func (ctx *Ctx) SetResHeader(key, val string) {
	ctx.original.Response.Header.Set(key, val)
}

func (ctx *Ctx) SetResContentType(contentType string) {
	ctx.SetResHeader("Content-Type", contentType)
}

func (ctx *Ctx) SetResStatusCode(statusCode int) {
	ctx.original.Response.SetStatusCode(statusCode)
}

func (ctx *Ctx) SetResBodyStreamWriter(writer func(w *bufio.Writer)) {
	ctx.original.Response.SetBodyStreamWriter(writer)
}

func (ctx *Ctx) CloseResBodyStream() error {
	return ctx.original.Response.CloseBodyStream()
}
