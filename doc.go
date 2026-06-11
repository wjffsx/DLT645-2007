// Package dlt645 implements the DL/T 645-2007 protocol for Chinese electric meter communication.
//
// This is the core protocol package, providing:
//   - Frame encoding/decoding (BuildFrame, ParseFrame, ParseFrameEnhanced)
//   - Address BCD conversion (AddressToBCD, BCDToAddress)
//   - Control code definitions and classification (IsResponse, IsError, HasMoreFrames)
//   - Data encryption/decryption (EncryptData, DecryptData, the 0x33 algorithm)
//   - Error handling with Chinese meter error descriptions
//   - Transport interface definition
//
// The high-level Client wraps the transport layer to provide convenient methods:
//
//	client := dlt645.NewClient(transport)
//	data, err := client.ReadData(ctx, "000000000001", "00010000")
//
// Sub-packages provide higher-level business logic:
//   - transport: Serial and mock transport implementations
//   - encoding: BCD, datetime, status word, and value parsing
//   - identifier: Data identifier registry (energy, demand, variable, etc.)
//   - demand: Demand data reading
//   - event: Event data reading
//   - freeze: Frozen data reading
//   - profile: Load profile reading
//   - discovery: Meter address discovery
//   - timesync: Time synchronization service
//   - sync: History data synchronization with checkpoint/resume
//
// See the project README and examples/ directory for complete usage examples.
package dlt645
