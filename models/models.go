package models

type User struct {
	ID    int
	Name  string
	Age   uint8
	Email string
}

type RTUSensorData struct {
	Sensor_ID string  `json:"sensor_id"`
	Value     float32 `json:"value"`
	Time      uint32  `json:"time"`
}

type SignedRTUData struct {
	RTU_ID    string          `json:"rtu_id"`
	PublicKey string          `json:"public_key"`
	Data      []RTUSensorData `json:"data"`
	Signature string          `json:"signature"`
}

type RawRTUData struct {
	RTU_ID    string          `json:"rtu_id"`
	PublicKey string          `json:"public_key"`
	Data      []RTUSensorData `json:"data"`
}
