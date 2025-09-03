package svc

import (
	"github.com/zeromicro/go-zero/zrpc"
	"go-zero/user/rpc/userclient"
	"go-zero/video/api/internal/config"
)

type ServiceContext struct {
	Config  config.Config
	UserRpc zrpc.RpcClientConf
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:  c,
		UserRpc: userclient.NewUser(zrpc.MustNewClient(c.UserRpc)),
	}
}
