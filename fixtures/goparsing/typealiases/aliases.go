package typealiases

import (
	"encoding/json"
	"time"
)

type Item struct {
	Name string `json:"name"`
}

type ItemAlias = Item

type CountAlias = int64

type TimeAlias = time.Time

type Base struct {
	ID string `json:"id"`
}

type BaseAlias = Base

// swagger:model aliasedFields
type AliasedFields struct {
	BaseAlias

	Raw     json.RawMessage `json:"raw"`
	Item    ItemAlias       `json:"item"`
	ItemPtr *ItemAlias      `json:"item_ptr"`
	Items   []ItemAlias     `json:"items"`
	Count   CountAlias      `json:"count"`
	Created TimeAlias       `json:"created"`
	Updated *TimeAlias      `json:"updated"`
}

// swagger:parameters putAliased
type AliasedParams struct {
	// in: query
	Count CountAlias `json:"count"`

	// in: body
	Body ItemAlias `json:"body"`
}

// swagger:response aliasedResponse
type AliasedResponse struct {
	// in: header
	Count CountAlias `json:"X-Count"`

	// in: body
	Body ItemAlias `json:"body"`
}
