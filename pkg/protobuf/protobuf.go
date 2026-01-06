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

package protobuf

import (
	"fmt"

	"github.com/fluxorio/fluxor/pkg/core"
	"google.golang.org/protobuf/proto"
)

// ProtobufEncode encodes a protobuf message to bytes (fail-fast).
// The value must implement proto.Message interface.
func ProtobufEncode(v interface{}) ([]byte, error) {
	// Fail-fast: validate input
	if v == nil {
		return nil, &core.EventBusError{Code: "INVALID_INPUT", Message: "cannot encode nil value"}
	}

	// Fail-fast: must be a proto.Message
	msg, ok := v.(proto.Message)
	if !ok {
		return nil, &core.EventBusError{
			Code:    "INVALID_INPUT",
			Message: fmt.Sprintf("value must implement proto.Message, got %T", v),
		}
	}

	// Encode using protobuf
	data, err := proto.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("protobuf encode failed: %w", err)
	}

	return data, nil
}

// ProtobufDecode decodes protobuf bytes to a message (fail-fast).
// The target must be a pointer to a struct that implements proto.Message.
func ProtobufDecode(data []byte, v interface{}) error {
	// Fail-fast: validate inputs
	if len(data) == 0 {
		return &core.EventBusError{Code: "INVALID_INPUT", Message: "cannot decode empty data"}
	}
	if v == nil {
		return &core.EventBusError{Code: "INVALID_INPUT", Message: "cannot decode into nil value"}
	}

	// Fail-fast: must be a pointer to proto.Message
	msg, ok := v.(proto.Message)
	if !ok {
		return &core.EventBusError{
			Code:    "INVALID_INPUT",
			Message: fmt.Sprintf("target must implement proto.Message, got %T", v),
		}
	}

	// Decode using protobuf
	if err := proto.Unmarshal(data, msg); err != nil {
		return fmt.Errorf("protobuf decode failed: %w", err)
	}

	return nil
}

// Codec provides a codec interface for protobuf serialization.
// This allows protobuf to be used as an alternative to JSON in EventBus.
type Codec struct{}

// Encode encodes a value to bytes.
func (c *Codec) Encode(v interface{}) ([]byte, error) {
	return ProtobufEncode(v)
}

// Decode decodes bytes to a value.
func (c *Codec) Decode(data []byte, v interface{}) error {
	return ProtobufDecode(data, v)
}

