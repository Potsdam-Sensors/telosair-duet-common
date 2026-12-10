package telosairduetcommon

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestMk4Var31Serial(t *testing.T) {
	line := "4 31 41042 123456 [1,2,3,4,5,6,7,8,9] 21.5 22.5 45.5 46.5 1001.25 123 456 200 1.25 0 1234 1.8356 0.1856 1.25"
	data, err := DuetDataFromSerialString(line, 1_800_000_000, true)
	if err != nil {
		t.Fatalf("failed to parse Mk4.31: %v", err)
	}
	var31, ok := data.(*DuetDataMk4Var31)
	if !ok {
		t.Fatalf("parsed type is %T, want *DuetDataMk4Var31", data)
	}
	if var31.H2s != 1.25 || var31.H2sAdc != 1234 || var31.H2sVolts != 1.8356 ||
		var31.H2sDeltaVolts != 0.1856 || var31.H2sPpmRaw != 1.25 {
		t.Fatalf("unexpected H2S values: %+v", var31)
	}
	if got := var31.ToMap("gateway")[KEY_GAS_H2S]; got != float32(1.25) {
		t.Errorf("H2S map value = %#v, want 1.25", got)
	}
}

func TestMk4Var31RadioBytes(t *testing.T) {
	buff := make([]byte, 2+DuetTypeMk4Var31.ExpectedBytes)
	buff[0], buff[1] = 4, 31
	payload := buff[2:]
	payload[0], payload[1] = 0, 200
	binary.LittleEndian.PutUint16(payload[2:4], 41042)
	binary.LittleEndian.PutUint16(payload[4:6], 456)
	binary.LittleEndian.PutUint32(payload[6:10], 123)
	binary.LittleEndian.PutUint32(payload[10:14], 123456)

	putFloat := func(offset int, value float32) {
		binary.LittleEndian.PutUint32(payload[offset:offset+4], math.Float32bits(value))
	}
	putFloat(14, 21.5)
	putFloat(18, 22.5)
	putFloat(22, 45.5)
	putFloat(26, 46.5)
	putFloat(30, 1001.25)
	for i := 0; i < 9; i++ {
		binary.LittleEndian.PutUint16(payload[34+i*2:36+i*2], uint16(i+1))
	}
	putFloat(52, 1.25)
	binary.LittleEndian.PutUint16(payload[56:58], uint16(1234))
	putFloat(58, 1.8356)
	putFloat(62, 0.1856)
	putFloat(66, 1.25)

	data, err := DuetDataFromRadioBytes(buff, 1_800_000_000, true, false)
	if err != nil {
		t.Fatalf("failed to parse Mk4.31 bytes: %v", err)
	}
	var31, ok := data.(*DuetDataMk4Var31)
	if !ok {
		t.Fatalf("parsed type is %T, want *DuetDataMk4Var31", data)
	}
	if var31.H2s != 1.25 || var31.H2sAdc != 1234 || var31.H2sVolts != 1.8356 ||
		var31.H2sDeltaVolts != 0.1856 || var31.H2sPpmRaw != 1.25 {
		t.Fatalf("unexpected H2S values: %+v", var31)
	}
}
