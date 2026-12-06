package errors

const (
	ChannelNotClosedCode int = iota
	TcpAcceptCode
	TcpReadCode
	WsReadMessageCode
	WsWriteMessageCode
	WsWritePingMessageCode
	WsInvalidMessageCode
	WsNoPongCode
	HttpNotFoundCode = 404
)
