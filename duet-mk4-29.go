package telosairduetcommon

import (
	"fmt"
	"strconv"
	"strings"
)

/* ~~ MK4 Var 29 - Aria binary UART, USB only ~~ */
var DuetTypeMk4Var29 = DuetTypeInfo{
	ExpectedBytes:        0, // Var29 has no radio representation.
	ExpectedStringLen:    24,
	StructInstanceGetter: func() DuetData { return &DuetDataMk4Var29{} },
	TypeAlias:            "Mk4.29",
}

// DuetDataMk4Var29 embeds Var28 so common sensor fields and behavior retain
// the same names. The UART histogram is adapted into AriaMeasurement as one
// legacy channel: height bins first, followed by ratio bins.
type DuetDataMk4Var29 struct {
	DuetDataMk4Var28

	AriaChannel               uint16
	AriaDetected              uint32
	AriaBinned                uint32
	AriaHeightBinCount        uint16
	AriaAuxiliaryChannelCount uint16
	AriaRatioBinCount         uint16
	AriaTotalBinCount         uint16
	AriaPm25Present           bool
	AriaPm25MilliUgm3         uint32
	AriaDiagnostics           []uint32
}

func (d *DuetDataMk4Var29) GetTypeInfo() DuetTypeInfo {
	return DuetTypeMk4Var29
}

func (d *DuetDataMk4Var29) String() string {
	return fmt.Sprintf("[Duet %d, Type 4.29 | Unix %d | %s | HTU: %s | SCD: %s | MPRLS: %s | SGP: %s | Aria: %s | Errstate %d | PoE Voltage %d]",
		d.SerialNumber, d.UnixSec, d.TempRh.String(), d.Htu.String(), d.Scd.String(),
		d.Mprls.String(), d.Sgp.String(), d.Aria.String(), d.SensorStates, d.PoeUsbVoltage)
}

func parseUintArray(token, name string, bitSize int) ([]uint64, error) {
	if len(token) < 2 || token[0] != '[' || token[len(token)-1] != ']' {
		return nil, fmt.Errorf("%s must be a bracketed array, got %q", name, token)
	}
	body := strings.TrimSpace(token[1 : len(token)-1])
	if body == "" {
		return []uint64{}, nil
	}
	parts := strings.Split(body, ",")
	values := make([]uint64, len(parts))
	for i, part := range parts {
		value, err := strconv.ParseUint(strings.TrimSpace(part), 10, bitSize)
		if err != nil {
			return nil, fmt.Errorf("failed to parse %s[%d] %q: %w", name, i, part, err)
		}
		values[i] = value
	}
	return values, nil
}

func parseUintField(token, name string, bitSize int) (uint64, error) {
	value, err := strconv.ParseUint(token, 10, bitSize)
	if err != nil {
		return 0, fmt.Errorf("failed to convert %s string %q: %w", name, token, err)
	}
	return value, nil
}

func (d *DuetDataMk4Var29) doPopulateFromSubStrings(splitStr []string) error {
	if len(splitStr) != DuetTypeMk4Var29.ExpectedStringLen-2 {
		return fmt.Errorf("expected %d Mk4.29 payload fields, got %d",
			DuetTypeMk4Var29.ExpectedStringLen-2, len(splitStr))
	}

	cur := 0
	serial, err := parseUintField(splitStr[cur], "DuetSerialNumber", 16)
	if err != nil {
		return err
	}
	d.SerialNumber = uint16(serial)
	cur++

	sampleTime, err := parseUintField(splitStr[cur], "SampleTime", 32)
	if err != nil {
		return err
	}
	d.SampleTimeMs = uint32(sampleTime)
	cur++

	channel, err := parseUintField(splitStr[cur], "aria channel", 16)
	if err != nil {
		return err
	}
	d.AriaChannel = uint16(channel)
	cur++
	detected, err := parseUintField(splitStr[cur], "aria detected", 32)
	if err != nil {
		return err
	}
	d.AriaDetected = uint32(detected)
	cur++
	binned, err := parseUintField(splitStr[cur], "aria binned", 32)
	if err != nil {
		return err
	}
	d.AriaBinned = uint32(binned)
	cur++

	heightCount, err := parseUintField(splitStr[cur], "aria height bin count", 16)
	if err != nil {
		return err
	}
	d.AriaHeightBinCount = uint16(heightCount)
	cur++
	auxCount, err := parseUintField(splitStr[cur], "aria auxiliary channel count", 16)
	if err != nil {
		return err
	}
	d.AriaAuxiliaryChannelCount = uint16(auxCount)
	cur++
	ratioCount, err := parseUintField(splitStr[cur], "aria ratio bin count", 16)
	if err != nil {
		return err
	}
	d.AriaRatioBinCount = uint16(ratioCount)
	cur++
	totalCount, err := parseUintField(splitStr[cur], "aria total bin count", 16)
	if err != nil {
		return err
	}
	d.AriaTotalBinCount = uint16(totalCount)
	cur++

	binValues, err := parseUintArray(splitStr[cur], "aria bins", 16)
	if err != nil {
		return err
	}
	if len(binValues) != int(d.AriaTotalBinCount) {
		return fmt.Errorf("aria total bin count is %d, but array contains %d values",
			d.AriaTotalBinCount, len(binValues))
	}
	bins := make([]uint16, len(binValues))
	for i, value := range binValues {
		bins[i] = uint16(value)
	}
	cur++

	pmPresent, err := parseUintField(splitStr[cur], "aria PM2.5 present", 1)
	if err != nil || pmPresent > 1 {
		return fmt.Errorf("invalid aria PM2.5-present value %q", splitStr[cur])
	}
	d.AriaPm25Present = pmPresent == 1
	cur++
	pm25, err := parseUintField(splitStr[cur], "aria PM2.5", 32)
	if err != nil {
		return err
	}
	d.AriaPm25MilliUgm3 = uint32(pm25)
	cur++

	diagnosticValues, err := parseUintArray(splitStr[cur], "aria diagnostics", 32)
	if err != nil {
		return err
	}
	d.AriaDiagnostics = make([]uint32, len(diagnosticValues))
	for i, value := range diagnosticValues {
		d.AriaDiagnostics[i] = uint32(value)
	}
	cur++

	if temp, err := strconv.ParseFloat(splitStr[cur], 32); err != nil {
		return fmt.Errorf("failed to convert htu temp string %q: %w", splitStr[cur], err)
	} else {
		d.Htu.Temp = float32(temp)
	}
	cur++
	if temp, err := strconv.ParseFloat(splitStr[cur], 32); err != nil {
		return fmt.Errorf("failed to convert scd temp string %q: %w", splitStr[cur], err)
	} else {
		d.Scd.Temp = float32(temp)
	}
	cur++
	if hum, err := strconv.ParseFloat(splitStr[cur], 32); err != nil {
		return fmt.Errorf("failed to convert htu hum string %q: %w", splitStr[cur], err)
	} else {
		d.Htu.Hum = float32(hum)
	}
	cur++
	if hum, err := strconv.ParseFloat(splitStr[cur], 32); err != nil {
		return fmt.Errorf("failed to convert scd hum string %q: %w", splitStr[cur], err)
	} else {
		d.Scd.Hum = float32(hum)
	}
	cur++
	if pressure, err := strconv.ParseFloat(splitStr[cur], 32); err != nil {
		return fmt.Errorf("failed to convert pressure string %q: %w", splitStr[cur], err)
	} else {
		d.Mprls.Pressure = float32(pressure)
	}
	cur++
	voc, err := parseUintField(splitStr[cur], "voc index", 32)
	if err != nil {
		return err
	}
	d.Sgp.VocIndex = uint32(voc)
	cur++
	co2, err := parseUintField(splitStr[cur], "co2", 16)
	if err != nil {
		return err
	}
	d.Scd.Co2 = uint16(co2)
	cur++
	voltage, err := parseUintField(splitStr[cur], "voltage", 8)
	if err != nil {
		return err
	}
	d.PoeUsbVoltage = uint8(voltage)
	cur++
	states, err := parseUintField(splitStr[cur], "sensor states", 8)
	if err != nil {
		return err
	}
	d.SensorStates = uint8(states)

	// Preserve Var28 dashboard naming for now. Ratio bins are appended to the
	// same legacy channel after the height bins.
	d.Aria.ProtocolVersion = 3
	d.Aria.BinCounts = [][][]uint16{{bins}}
	d.Aria.SampleUs = []uint32{1_000_000}
	d.Aria.OpcError = []uint8{0}
	d.Aria.ComputeBinCountsPerSecond()
	CombineTempRhMeasurements(d.Htu, d.Scd, &d.TempRh)
	return nil
}

func (d *DuetDataMk4Var29) doPopulateFromBytes([]byte) error {
	return fmt.Errorf("Mk4.29 does not support radio byte samples")
}

func (d *DuetDataMk4Var29) ToMap(gatewaySerial string) map[string]any {
	result := d.DuetDataMk4Var28.ToMap(gatewaySerial)
	result[KEY_DEVICE_TYPE] = 4.29
	return result
}
