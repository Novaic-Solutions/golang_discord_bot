package data

type ReceiveEvent struct {
	t string `json:"t"`
	s int `json:"s"`
	op int `json:"op"`
	d any `json:"d"`
}

type SendEvent struct {
	op int
	d any
}
