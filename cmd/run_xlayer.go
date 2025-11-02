package main

import (
	"fmt"
	"os"

	"github.com/0xPolygon/zkevm-bridge-service/log"
	"github.com/0xPolygon/zkevm-bridge-service/xlayer/nacos"
)

const (
	podIpEnv = "MY_POD_IP"
)

func registerNacos(cfg nacos.Config) {
	if cfg.NacosUrls == "" {
		log.Warn("NacosUrls is not configured")
		return
	}

	var err error
	externalListenAddr := getExternalListenAddr(cfg)
	err = nacos.InitNacosClient(cfg.NacosUrls, cfg.NamespaceId, cfg.ApplicationName, externalListenAddr)
	log.Debugf("Init nacos NacosUrls[%s] NamespaceId[%s] ApplicationName[%s] ExternalListenAddr[%s] Error[%v]", cfg.NacosUrls, cfg.NamespaceId, cfg.ApplicationName, externalListenAddr, err)
}

func getExternalListenAddr(cfg nacos.Config) string {
	externalIP := cfg.ExternalIP
	if os.Getenv(podIpEnv) != "" {
		externalIP = os.Getenv(podIpEnv)
		log.Info("External IP replaced by env `MY_POD_IP`", "ExternalIP", externalIP)
	}

	return fmt.Sprintf("%s:%d", externalIP, cfg.ExternalPort)
}
