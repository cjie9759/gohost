package main

import (
	"crypto/tls"
	"fmt"
	"gohost/base"
	"gohost/client"
	hostinfo "gohost/hostInfo"
	"gohost/rpc"
	"log"
	"os"
	"strings"
	"testing"
	"time"
)

func init() {
	base.IsTest = true
	base.LosTime = time.Minute

	err := os.Setenv("GOHOST_WEBHOOK", "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=7ac5d6b3-0cad-4703-bfdb-6444d17ccaf0")
	if err != nil {
		log.Println(err)
	}
	os.Setenv("GOHOST_DSN", "file::memory:?cache=shared")
	if err != nil {
		log.Println(err)
	}
}
func Test(t *testing.T) {
	base.Is_server = true
	base.Init()
	err := base.DB.AutoMigrate(&hostinfo.HostInfo{})
	if err != nil {
		log.Panic("db connect fail:", err)
	}

	base.Listen = []string{"127.0.0.1:12398"}
	rpc.TlsService()
}

func TestClient(t *testing.T) {
	base.Init()
	client.NewClien(rpc.NewClient("127.0.0.1:12398")).Run()
}
func TestUser(t *testing.T) {
	base.Init()
	// rpc.NewClient("t.cjic.win:17126").Save(hostinfo.GetHostInfo())
	// rpc.NewClient("127.0.0.1:12398").GetData()
	d := rpc.NewClient("t.cjic.win:17126").GetData()
	for _, v := range d {
		fmt.Println(v.HostName)
	}
}

func TestSsl(t *testing.T) {
	ds := []string{
		"t.cjic.win:40445",
		"dog.cjic.win",
		// "blog.cjic.win:444",
	}

	for _, v := range ds {
		if !strings.Contains(v, ":") {
			v = v + ":443"
		}

		res, err := tls.Dial("tcp", v, &tls.Config{InsecureSkipVerify: true})
		if err != nil {
			fmt.Println(err)
			// return
			continue
		}

		csi := res.ConnectionState().PeerCertificates[0]
		fmt.Printf("\n%s\n", v)
		fmt.Printf("\ttime: %s  %s  %d\n", csi.NotBefore.Format(time.RFC3339), csi.NotAfter.Format(time.RFC3339), res.ConnectionState().Version)
		fmt.Printf("\tdomain:\n\t\t%s\n", strings.Join(csi.DNSNames, "\n\t\t"))
	}

}
