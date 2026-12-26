package dtos

type Register struct {
	Email    string `json:"email"`
	Username string `json:"username"`
}

type GetCode struct {
	Email string `json:"email"`
}

type Verify struct {
	Code  string `json:"code"`
	Email string `json:"email"`
}

type Update struct {
	DailyKcal *uint   `json:"dailyKcal"`
	Username  *string `json:"username"`
}
