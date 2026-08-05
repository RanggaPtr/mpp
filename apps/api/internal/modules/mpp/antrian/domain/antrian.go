package domain

import "time"

// AntrianSource represents how the queue item was created
type AntrianSource string
const (
	SourceBooking       AntrianSource = "BOOKING"
	SourceWalkIn        AntrianSource = "WALK_IN"
	SourceSecondService AntrianSource = "SECOND_SERVICE"
)

// AntrianStatus represents the lifecycle of a queue item
type AntrianStatus string
const (
	StatusWaiting     AntrianStatus = "WAITING"
	StatusCalled      AntrianStatus = "CALLED"
	StatusServing     AntrianStatus = "SERVING"
	StatusHold        AntrianStatus = "HOLD"
	StatusDone        AntrianStatus = "DONE"
	StatusSkipped     AntrianStatus = "SKIPPED"
	StatusTransferred AntrianStatus = "TRANSFERRED"
	StatusQueuedNext  AntrianStatus = "QUEUED_NEXT"
	StatusCancelled   AntrianStatus = "CANCELLED"
)

// Antrian represents an active queue item
type Antrian struct {
	ID               string        `json:"id"`
	BookingID        *string       `json:"booking_id,omitempty"` // NULL for walk-in
	PemohonID        string        `json:"pemohon_id"`
	InstansiID       string        `json:"instansi_id"`
	JenisLayananID   string        `json:"jenis_layanan_id"`
	
	Nomor            string        `json:"nomor"`
	NomorSeq         int           `json:"nomor_seq"`
	QueueDate        time.Time     `json:"queue_date"`
	
	Source           AntrianSource `json:"source"`
	Status           AntrianStatus `json:"status"`
	
	LoketID          *string       `json:"loket_id,omitempty"`
	CallCount        int           `json:"call_count"`
	Priority         int           `json:"priority"`
	FoVerified       *bool         `json:"fo_verified,omitempty"`
	
	ParentAntrianID  *string       `json:"parent_antrian_id,omitempty"`
	
	QueuedAt         time.Time     `json:"queued_at"`
	CalledAt         *time.Time    `json:"called_at,omitempty"`
	ServedAt         *time.Time    `json:"served_at,omitempty"`
	DoneAt           *time.Time    `json:"done_at,omitempty"`
	
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
}
