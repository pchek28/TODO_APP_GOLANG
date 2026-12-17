package core_sso

import (
	"fmt"

	ssov1 "github.com/pchek28/protos/gen/go/sso"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func NewClient(addr string) (ssov1.AuthClient, *grpc.ClientConn, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, fmt.Errorf("create sso client: %w", err)
	}

	return ssov1.NewAuthClient(conn), conn, nil
}
