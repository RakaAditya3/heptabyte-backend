package newsletter

type CreateSubscriberRequest struct {
	Email string `json:"email" binding:"required"`
}
