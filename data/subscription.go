package data

type Subscription struct {
	Id *int64 `json:"id,omitempty"`
	User_id *int64 `json:"user_id,omitempty"`
	Sku_id *[]int64 `json:"sku_id,omitempty"`
	Entitlement_id *[]int64 `json:"entitlement_id,omitempty"`
	Renewal_sku_id *[]int64 `json:"renewal_sku_id,omitempty"`
	Current_period_start *string `json:"current_period_start,omitempty"`
	Current_period_end *string `json:"current_period_end,omitempty"`
	Status *int `json:"status,omitempty"`
	Cancelled_at *string `json:"cancelled_at,omitempty"`
	Country *string `json:"country,omitempty"`
}