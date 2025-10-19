package chatinternal

import (
	"AIWorkHelper/internal/config"
	"AIWorkHelper/internal/svc"
	"AIWorkHelper/pkg/conf"
	"fmt"
	"path/filepath"
)

var svcTest *svc.ServiceContext

func init() {
	var c config.Config
	conf.MustLoad(filepath.Join("../../../etc/api.yaml"), &c)

	fmt.Println(c)

	svc, err := svc.NewServiceContext(c)
	if err != nil {
		panic(err)
	}

	svcTest = svc
}
