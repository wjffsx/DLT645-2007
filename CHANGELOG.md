# Changelog

## v0.1.0 (2026-06-11)

Initial release of the DL/T 645-2007 Go implementation.

### Added

- **Protocol Core**: Frame building (`BuildFrame`), parsing (`ParseFrame`, `ParseFrameEnhanced`), checksum calculation, data encryption/decryption (0x33 algorithm)
- **Control Codes**: Full 14 control code types for reading, writing, freezing, time sync, address management, etc.
- **Address Encoding**: BCD address ↔ 12-digit string conversion with validation
- **Protocol Client**: High-level `Client` with `ReadData`, `ReadDataBatch`, `ReadSubsequent`, `WriteData`, `Freeze`, `BroadcastTimeSync`, `ReadAddress`, `ReadBlock`, `ChangeBaudRate`, `WriteAddress`, `WriteFreezePeriod`, `WriteDemandClearTime`, `WriteEventClear`, `WriteProfileStartTime`. Built-in retry, timeout, and communication statistics
- **Transport Interface**: `Transport` interface with serial and mock implementations
- **Serial Transport**: Serial port communication via `go.bug.st/serial`, configurable baud rate, data bits, parity, stop bits, timeout
- **Mock Transport**: In-memory transport for unit testing
- **Encoding Layer**:
  - BCD encoding/decoding with precomputed lookup tables (zero-allocation)
  - Date/time parsing (7-byte BCD: YYMMDDWWhhmmss)
  - Signed value parsing
  - Status word bit parsing
- **Identifier Registry**: 7 categories with hundreds of predefined data identifiers
  - Energy (active/reactive, forward/reverse, by tariff)
  - Demand (max demand and occurrence time)
  - Variables (voltage, current, power, frequency, power factor, phase angle)
  - Frozen data (daily/monthly freeze)
  - Events (overcurrent, voltage loss, phase loss, undervoltage, etc.)
  - Parameters (date/time, password, transformer ratio, tariff, time zone)
  - Load profile
- **Business Modules**:
  - Demand data reader
  - Event data reader (9 event types with counts, duration, timestamps)
  - Frozen data reader (daily/monthly, range query)
  - Load profile reader (block reading, time range filtering, 3 predefined schemes)
  - Meter address discovery (single + range scan)
  - Time sync service (read time, check offset, broadcast time sync)
  - History data sync service (6 task types, checkpoint/resume, progress reporting)
- **Documentation**: DL/T 645-2007 standard PDF, DL/T 1490-2024, DL/T 1491-2024
- **Testing**: Comprehensive unit tests across all packages
