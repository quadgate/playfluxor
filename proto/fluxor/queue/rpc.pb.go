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
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
	reflect "reflect"
	sync "sync"
	unsafe "unsafe"
)

const (
	// Verify that this generated code is sufficiently up-to-date.
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)
	// Verify that runtime/protoimpl is sufficiently up-to-date.
	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

// GetCacheRequest represents a cache lookup request
type GetCacheRequest struct {
	state protoimpl.MessageState `protogen:"open.v1"`
	// CacheKey is the cache key to retrieve
	CacheKey string `protobuf:"bytes,1,opt,name=cache_key,json=cacheKey,proto3" json:"cache_key,omitempty"`
	// Optional additional request data (encoded as JSON bytes)
	Data          map[string]string `protobuf:"bytes,2,rep,name=data,proto3" json:"data,omitempty" protobuf_key:"bytes,1,opt,name=key" protobuf_val:"bytes,2,opt,name=value"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetCacheRequest) Reset() {
	*x = GetCacheRequest{}
	mi := &file_proto_fluxor_queue_rpc_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetCacheRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetCacheRequest) ProtoMessage() {}

func (x *GetCacheRequest) ProtoReflect() protoreflect.Message {
	mi := &file_proto_fluxor_queue_rpc_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use GetCacheRequest.ProtoReflect.Descriptor instead.
func (*GetCacheRequest) Descriptor() ([]byte, []int) {
	return file_proto_fluxor_queue_rpc_proto_rawDescGZIP(), []int{0}
}

func (x *GetCacheRequest) GetCacheKey() string {
	if x != nil {
		return x.CacheKey
	}
	return ""
}

func (x *GetCacheRequest) GetData() map[string]string {
	if x != nil {
		return x.Data
	}
	return nil
}

// GetCacheResponse represents a cache lookup response
type GetCacheResponse struct {
	state protoimpl.MessageState `protogen:"open.v1"`
	// Success indicates if the request was successful
	Success bool `protobuf:"varint,1,opt,name=success,proto3" json:"success,omitempty"`
	// Data contains the response data (from cache)
	Data []byte `protobuf:"bytes,2,opt,name=data,proto3" json:"data,omitempty"`
	// Error message if request failed
	Error         string `protobuf:"bytes,3,opt,name=error,proto3" json:"error,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetCacheResponse) Reset() {
	*x = GetCacheResponse{}
	mi := &file_proto_fluxor_queue_rpc_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetCacheResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetCacheResponse) ProtoMessage() {}

func (x *GetCacheResponse) ProtoReflect() protoreflect.Message {
	mi := &file_proto_fluxor_queue_rpc_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use GetCacheResponse.ProtoReflect.Descriptor instead.
func (*GetCacheResponse) Descriptor() ([]byte, []int) {
	return file_proto_fluxor_queue_rpc_proto_rawDescGZIP(), []int{1}
}

func (x *GetCacheResponse) GetSuccess() bool {
	if x != nil {
		return x.Success
	}
	return false
}

func (x *GetCacheResponse) GetData() []byte {
	if x != nil {
		return x.Data
	}
	return nil
}

func (x *GetCacheResponse) GetError() string {
	if x != nil {
		return x.Error
	}
	return ""
}

var File_proto_fluxor_queue_rpc_proto protoreflect.FileDescriptor

const file_proto_fluxor_queue_rpc_proto_rawDesc = "" +
	"\n" +
	"\x1cproto/fluxor/queue/rpc.proto\x12\ffluxor.queue\"\xa4\x01\n" +
	"\x0fGetCacheRequest\x12\x1b\n" +
	"\tcache_key\x18\x01 \x01(\tR\bcacheKey\x12;\n" +
	"\x04data\x18\x02 \x03(\v2'.fluxor.queue.GetCacheRequest.DataEntryR\x04data\x1a7\n" +
	"\tDataEntry\x12\x10\n" +
	"\x03key\x18\x01 \x01(\tR\x03key\x12\x14\n" +
	"\x05value\x18\x02 \x01(\tR\x05value:\x028\x01\"V\n" +
	"\x10GetCacheResponse\x12\x18\n" +
	"\asuccess\x18\x01 \x01(\bR\asuccess\x12\x12\n" +
	"\x04data\x18\x02 \x01(\fR\x04data\x12\x14\n" +
	"\x05error\x18\x03 \x01(\tR\x05error2U\n" +
	"\bQueueRPC\x12I\n" +
	"\bGetCache\x12\x1d.fluxor.queue.GetCacheRequest\x1a\x1e.fluxor.queue.GetCacheResponseB/Z-github.com/fluxorio/fluxor/proto/fluxor/queueb\x06proto3"

var (
	file_proto_fluxor_queue_rpc_proto_rawDescOnce sync.Once
	file_proto_fluxor_queue_rpc_proto_rawDescData []byte
)

func file_proto_fluxor_queue_rpc_proto_rawDescGZIP() []byte {
	file_proto_fluxor_queue_rpc_proto_rawDescOnce.Do(func() {
		file_proto_fluxor_queue_rpc_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_proto_fluxor_queue_rpc_proto_rawDesc), len(file_proto_fluxor_queue_rpc_proto_rawDesc)))
	})
	return file_proto_fluxor_queue_rpc_proto_rawDescData
}

var file_proto_fluxor_queue_rpc_proto_msgTypes = make([]protoimpl.MessageInfo, 3)
var file_proto_fluxor_queue_rpc_proto_goTypes = []any{
	(*GetCacheRequest)(nil),  // 0: fluxor.queue.GetCacheRequest
	(*GetCacheResponse)(nil), // 1: fluxor.queue.GetCacheResponse
	nil,                      // 2: fluxor.queue.GetCacheRequest.DataEntry
}
var file_proto_fluxor_queue_rpc_proto_depIdxs = []int32{
	2, // 0: fluxor.queue.GetCacheRequest.data:type_name -> fluxor.queue.GetCacheRequest.DataEntry
	0, // 1: fluxor.queue.QueueRPC.GetCache:input_type -> fluxor.queue.GetCacheRequest
	1, // 2: fluxor.queue.QueueRPC.GetCache:output_type -> fluxor.queue.GetCacheResponse
	2, // [2:3] is the sub-list for method output_type
	1, // [1:2] is the sub-list for method input_type
	1, // [1:1] is the sub-list for extension type_name
	1, // [1:1] is the sub-list for extension extendee
	0, // [0:1] is the sub-list for field type_name
}

func init() { file_proto_fluxor_queue_rpc_proto_init() }
func file_proto_fluxor_queue_rpc_proto_init() {
	if File_proto_fluxor_queue_rpc_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_proto_fluxor_queue_rpc_proto_rawDesc), len(file_proto_fluxor_queue_rpc_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   3,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_proto_fluxor_queue_rpc_proto_goTypes,
		DependencyIndexes: file_proto_fluxor_queue_rpc_proto_depIdxs,
		MessageInfos:      file_proto_fluxor_queue_rpc_proto_msgTypes,
	}.Build()
	File_proto_fluxor_queue_rpc_proto = out.File
	file_proto_fluxor_queue_rpc_proto_goTypes = nil
	file_proto_fluxor_queue_rpc_proto_depIdxs = nil
}
