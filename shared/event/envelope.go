package event

type Envelope struct {
	EventID     string `json:"event_id"`
	ShipmentID  string `json:"shipment_id"`
	SequenceNo  int    `json:"sequence_no"`
	Status      string `json:"status"`
	FromAddress string `json:"from_address"`
	ToAddress   string `json:"to_address"`
	EventHash   string `json:"event_hash"`
	SigTo       string `json:"sig_to"`
	SigFrom     string `json:"sig_from"`
	EmittedAt   int64  `json:"emitted_at"`
}
