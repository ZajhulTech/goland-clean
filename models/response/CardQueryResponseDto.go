package response

type CardQueryResponseDto struct {
	Points             float64              `json:"points"`
	CardNumber         string               `json:"card_number"`
	CardBase64         string               `json:"card_base64"`
	Birthdate          string               `json:"birthdate"`
	Email              string               `json:"email"`
	Transactions       int                  `json:"transactions"`
	Level              string               `json:"level"`
	IsNewRewardEnabled bool                 `json:"is_new_reward_enabled "`
	Rewards            []RewardDto          `json:"rewards"`
	LastTransactions   []LastTransactionDto `json:"last_transactions"`
}

type RewardDto struct {
	RewardID    int    `json:"reward_id"`
	Description string `json:"description"`
	Name        string `json:"name"`
	Redeem      string `json:"redeem"`
}

type LastTransactionDto struct {
	StoreName           string  `json:"store_name"`
	AmountSold          float64 `json:"amount_sold"`
	PointsRedeem        float64 `json:"points_redeem"`
	PointsByTransaction float64 `json:"points_by_transaction"`
	Ticket              string  `json:"ticket"`
}
