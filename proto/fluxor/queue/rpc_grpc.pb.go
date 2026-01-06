// Copyright (c) 2024-2026 Fluxor Framework
// All rights reserved.
//
// This source code is proprietary and confidential.
// Unauthorized copying, modification, distribution, or use of this software,
// via any medium is strictly prohibited without the express written permission
// of Fluxor Framework.
//
// This code is provided as an example for demonstration purposes only.
// Redistribution or sharing of this source code is not permitted.
//
// License: Proprietary - All Rights Reserved
// For licensing inquiries, please contact: caokhang91@gmail.com

package queue

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

// This is a compile-time assertion to ensure that this generated file
// is compatible with the grpc package it is being compiled against.
// Requires gRPC-Go v1.64.0 or later.
const _ = grpc.SupportPackageIsVersion9

const (
	QueueRPC_GetCache_FullMethodName = "/fluxor.queue.QueueRPC/GetCache"
)

// QueueRPCClient is the client API for QueueRPC service.
//
// For semantics around ctx use and closing/ending streaming RPCs, please refer to https://pkg.go.dev/google.golang.org/grpc/?tab=doc#ClientConn.NewStream.
//
// QueueRPC service provides RPC operations for queue-based cache operations
type QueueRPCClient interface {
	// GetCache retrieves cached data by key
	GetCache(ctx context.Context, in *GetCacheRequest, opts ...grpc.CallOption) (*GetCacheResponse, error)
}

type queueRPCClient struct {
	cc grpc.ClientConnInterface
}

func NewQueueRPCClient(cc grpc.ClientConnInterface) QueueRPCClient {
	return &queueRPCClient{cc}
}

func (c *queueRPCClient) GetCache(ctx context.Context, in *GetCacheRequest, opts ...grpc.CallOption) (*GetCacheResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetCacheResponse)
	err := c.cc.Invoke(ctx, QueueRPC_GetCache_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// QueueRPCServer is the server API for QueueRPC service.
// All implementations must embed UnimplementedQueueRPCServer
// for forward compatibility.
//
// QueueRPC service provides RPC operations for queue-based cache operations
type QueueRPCServer interface {
	// GetCache retrieves cached data by key
	GetCache(context.Context, *GetCacheRequest) (*GetCacheResponse, error)
	mustEmbedUnimplementedQueueRPCServer()
}

// UnimplementedQueueRPCServer must be embedded to have
// forward compatible implementations.
//
// NOTE: this should be embedded by value instead of pointer to avoid a nil
// pointer dereference when methods are called.
type UnimplementedQueueRPCServer struct{}

func (UnimplementedQueueRPCServer) GetCache(context.Context, *GetCacheRequest) (*GetCacheResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method GetCache not implemented")
}
func (UnimplementedQueueRPCServer) mustEmbedUnimplementedQueueRPCServer() {}
func (UnimplementedQueueRPCServer) testEmbeddedByValue()                  {}

// UnsafeQueueRPCServer may be embedded to opt out of forward compatibility for this service.
// Use of this interface is not recommended, as added methods to QueueRPCServer will
// result in compilation errors.
type UnsafeQueueRPCServer interface {
	mustEmbedUnimplementedQueueRPCServer()
}

func RegisterQueueRPCServer(s grpc.ServiceRegistrar, srv QueueRPCServer) {
	// If the following call panics, it indicates UnimplementedQueueRPCServer was
	// embedded by pointer and is nil.  This will cause panics if an
	// unimplemented method is ever invoked, so we test this at initialization
	// time to prevent it from happening at runtime later due to I/O.
	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&QueueRPC_ServiceDesc, srv)
}

func _QueueRPC_GetCache_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetCacheRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(QueueRPCServer).GetCache(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: QueueRPC_GetCache_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(QueueRPCServer).GetCache(ctx, req.(*GetCacheRequest))
	}
	return interceptor(ctx, in, info, handler)
}

// QueueRPC_ServiceDesc is the grpc.ServiceDesc for QueueRPC service.
// It's only intended for direct use with grpc.RegisterService,
// and not to be introspected or modified (even as a copy)
var QueueRPC_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "fluxor.queue.QueueRPC",
	HandlerType: (*QueueRPCServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "GetCache",
			Handler:    _QueueRPC_GetCache_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "proto/fluxor/queue/rpc.proto",
}
