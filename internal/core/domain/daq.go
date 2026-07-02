// Package domain contains the core business objects of the monitoring
// system. It has no dependency on any framework, transport or storage
// technology.
package domain

import "time"

// Position is a geographic location expressed in WGS84 (SRID 4326).
type Position struct {
	Lat float64
	Lon float64
}

// DAQType identifies a kind of data acquisition device (e.g. "weather-station",
// "water-level-sensor", "air-quality-sensor"). Each type is free to carry its
// own set of measurements in Reading.Data.
type DAQType string

// DAQ is the minimum common information the system tracks for every data
// acquisition device, regardless of its type.
type DAQ struct {
	ID       string
	Type     DAQType
	Position Position
	LastSeen time.Time
}

// Reading is a single piece of information sent by a DAQ. Besides the
// common attributes (DAQ id, position, timestamp), it carries an
// arbitrary, type-specific payload so that different kinds of DAQs can
// report different kinds of measurements without changing the core model.
type Reading struct {
	DAQID     string
	Type      DAQType
	Position  Position
	Timestamp time.Time
	Data      map[string]any
}
