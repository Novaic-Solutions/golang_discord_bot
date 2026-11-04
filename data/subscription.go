package data

type Subscription struct {
	Id                   *string   `json:"id,omitempty"`
	User_id              *string   `json:"user_id,omitempty"`
	Sku_id               *[]string `json:"sku_id,omitempty"`
	Entitlement_id       *[]string `json:"entitlement_id,omitempty"`
	Renewal_sku_id       *[]string `json:"renewal_sku_id,omitempty"`
	Current_period_start *string   `json:"current_period_start,omitempty"`
	Current_period_end   *string   `json:"current_period_end,omitempty"`
	Status               *int      `json:"status,omitempty"`
	Cancelled_at         *string   `json:"cancelled_at,omitempty"`
	Country              *string   `json:"country,omitempty"`
}
