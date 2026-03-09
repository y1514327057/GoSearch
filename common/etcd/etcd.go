package etcd

import (
	"context"
	"fmt"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

// ServerRegister
type EtcdRegister struct {
	Client  *clientv3.Client
	LeaseID clientv3.LeaseID
	cancel  context.CancelFunc
}

func ServiceRegister(ctx context.Context, endpoints []string, key, val string, ttl int64) (*EtcdRegister, error) {
	//创建租约
	//Client
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   endpoints,
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return nil, err
	}
	//New Lease
	lease := clientv3.NewLease(cli)
	grant, err := lease.Grant(ctx, ttl)
	if err != nil {
		return nil, err
	}
	//绑定键值到租约
	_, err = cli.Put(ctx, key, val, clientv3.WithLease(grant.ID))
	if err != nil {
		return nil, err
	}
	//启动心跳检测
	alive, err := lease.KeepAlive(ctx, grant.ID)
	if err != nil {
		return nil, err
	}
	//为了隔离
	ctx, cancel := context.WithCancel(ctx)
	go func() {
		for {
			select {
			case ka := <-alive:
				fmt.Printf("心跳续约中: 租约ID %d, 响应: %v\n", grant.ID, ka.TTL)
			case <-ctx.Done():
				return
			}
		}
	}()
	return &EtcdRegister{
		Client:  cli,
		LeaseID: grant.ID,
		cancel:  cancel,
	}, nil
}
func (s *EtcdRegister) Close() {
	s.cancel()
	//设置Revoke时间
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	s.Client.Revoke(ctx, s.LeaseID)
	s.Client.Close()
}
