package data

type Poll struct {
	Question PollMedia `json:"question,omitempty"`
	Answers []PollAnswer `json:"answers,omitempty"`
	Expiry string `json:"expiry,omitempty"`
	Allow_multiselect *bool `json:"allow_multiselect,omitempty"`
	Layout_type *int `json:"layout_type,omitempty"`
	Results []*PollResult `json:"results,omitempty"`
}

type PollMedia struct {
	Text *string `json:"text,omitempty"`
	Emoji *Emoji `json:"emoji,omitempty"`
}

type PollAnswer struct {
	Answer_id *int `json:"answer_id,omitempty"`
	Poll_media PollMedia `json:"poll_media,omitempty"`
}

type PollResult struct {
	Is_finalized *bool `json:"is_finalized,omitempty"`
	Answer_counts []PollAnswerCount `json:"answer_counts,omitempty"`
}

type PollAnswerCount struct {
	Id *int `json:"id,omitempty"`
	Count *int `json:"count,omitempty"`
	Me_voted *bool `json:"me_voted,omitempty"`
}

type PollRequest struct {
	Question PollMedia `json:"question,omitempty"`
	Answers []PollAnswer `json:"answers,omitempty"`
	Expiry string `json:"expiry,omitempty"`
	Allow_multiselect *bool `json:"allow_multiselect,omitempty"`
	Layout_type *int `json:"layout_type,omitempty"`
}