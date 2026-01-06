// Copyright (c) 2024-2028 Fluxor Framework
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
	"encoding/json"
	"fmt"
)

// JSONEncode encodes v to JSON bytes
func JSONEncode(v interface{}) ([]byte, error) {
	if data, ok := v.([]byte); ok {
		return data, nil
	}
	return json.Marshal(v)
}

// JSONDecode decodes JSON bytes into v
func JSONDecode(data []byte, v interface{}) error {
	if v == nil {
		return &Error{Code: "INVALID_INPUT", Message: "decode target cannot be nil"}
	}
	return json.Unmarshal(data, v)
}

// ValidateContext validates context (fail-fast)
func ValidateContext(ctx interface{}) {
	if ctx == nil {
		panic("context cannot be nil")
	}
}

// ValidateQueueName validates queue name (fail-fast)
func ValidateQueueName(name string) error {
	if name == "" {
		return &Error{Code: "INVALID_INPUT", Message: "queue name cannot be empty"}
	}
	if len(name) > 255 {
		return &Error{Code: "INVALID_INPUT", Message: fmt.Sprintf("queue name too long: %d > 255", len(name))}
	}
	return nil
}

// ValidateExchangeName validates exchange name (fail-fast)
func ValidateExchangeName(name string) error {
	if name == "" {
		return &Error{Code: "INVALID_INPUT", Message: "exchange name cannot be empty"}
	}
	if len(name) > 255 {
		return &Error{Code: "INVALID_INPUT", Message: fmt.Sprintf("exchange name too long: %d > 255", len(name))}
	}
	return nil
}

