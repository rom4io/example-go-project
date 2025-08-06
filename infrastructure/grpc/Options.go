package grpc

type ServerOptions struct {
	MaxRecvMsgSize int
}

type GatewayOptions struct {
	MaxCallRecvMsgSize int
}
