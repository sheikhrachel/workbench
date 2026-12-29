package workbench_service

import (
	"os"
	"time"

	"github.com/integralist/go-elasticache/elasticache"

	aws "github.com/sheikhrachel/workbench/api_common/aws_utils"
	"github.com/sheikhrachel/workbench/api_common/call"
)

type WorkbenchService struct {
	aws             *aws.AWSClient
	memcachedClient *elasticache.Client
}

func New(cc call.Call, awsClient *aws.AWSClient) *WorkbenchService {
	service := &WorkbenchService{aws: awsClient}
	service.setupMemcached(cc)
	return service
}

// setupMemcached bounds startup time even if ElastiCache discovery is slow.
func (s *WorkbenchService) setupMemcached(cc call.Call) {
	if os.Getenv("ELASTICACHE_ENDPOINT") == "" {
		return
	}

	// Discovery can finish after the timeout. Only the caller updates the service.
	ready := make(chan *elasticache.Client, 1)
	go func() {
		client, err := elasticache.New()
		if err != nil {
			cc.InfoF("Memcached unavailable: %v", err)
			ready <- nil
			return
		}
		ready <- client
	}()
	select {
	case s.memcachedClient = <-ready:
	case <-time.After(3 * time.Second):
		cc.InfoF("Memcached discovery timed out")
	}
}
