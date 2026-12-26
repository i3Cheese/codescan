// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package response_generic

// swagger:model
type Order struct {
	ID string `json:"id"`
}

type Wrapper[T any] struct {
	Trace string `json:"X-Trace"`

	// in: body
	Body struct {
		Payload T `json:"payload"`
	}
}

// swagger:response AliasedOrder
type AliasedOrder = Wrapper[Order]

// swagger:response EmbeddedOrder
type EmbeddedOrder struct{ Wrapper[Order] }

// swagger:response AliasedBool
type AliasedBool = Wrapper[bool]

// swagger:response EmbeddedBool
type EmbeddedBool struct{ Wrapper[bool] }
