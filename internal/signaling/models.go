package signaling

const (
	MsgOffer     = "offer"
	MsgAnswer    = "answer"
	MsgCandidate = "candidate"
	MsgError     = "error"
)

type Message struct {
	Type    string `json:"type"`
	Payload string `json:"payload"`
}
