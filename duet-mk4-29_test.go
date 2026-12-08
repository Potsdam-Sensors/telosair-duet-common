package telosairduetcommon

import "testing"

func TestMk4Var29SerialVariableBins(t *testing.T) {
	line := "4 29 41045 123456 0 27 26 3 1 2 5 [10,20,30,40,50] 1 12500 [] 21.5 22.5 45.5 46.5 1.25 123 456 200 0"
	data, err := DuetDataFromSerialString(line, 1_800_000_000, true)
	if err != nil {
		t.Fatalf("failed to parse Mk4.29: %v", err)
	}
	var29, ok := data.(*DuetDataMk4Var29)
	if !ok {
		t.Fatalf("parsed type is %T, want *DuetDataMk4Var29", data)
	}
	if var29.AriaHeightBinCount != 3 || var29.AriaRatioBinCount != 2 ||
		len(var29.Aria.BinCounts) != 1 || len(var29.Aria.BinCounts[0]) != 1 ||
		len(var29.Aria.BinCounts[0][0]) != 5 {
		t.Fatalf("unexpected Aria dimensions: %+v", var29)
	}

	values := var29.ToMap("gateway")
	for index, want := range []float32{10, 20, 30, 40, 50} {
		key := "aria_ch0_bin" + string(rune('0'+index))
		if got, ok := values[key].(float32); !ok || got != want {
			t.Errorf("%s = %#v, want %v", key, values[key], want)
		}
	}
	if got := values[KEY_DEVICE_TYPE]; got != 4.29 {
		t.Errorf("device type = %#v, want 4.29", got)
	}
}

func TestMk4Var29RejectsMismatchedBinCount(t *testing.T) {
	line := "4 29 41045 123456 0 27 26 3 0 0 3 [10,20] 0 0 [] 21.5 22.5 45.5 46.5 1.25 123 456 200 0"
	if _, err := DuetDataFromSerialString(line, 1_800_000_000, true); err == nil {
		t.Fatal("expected mismatched bin count to fail")
	}
}
