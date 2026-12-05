package common

const (
	HEADER_SIZE = 4
)

func GetByteMsg(data [][]byte) []byte {
	lengths := make([]uint32, len(data))
	total := 0
	for i := 0; i < len(data); i++ {
		lengths[i] = uint32(len(data[i]))
		total += len(data[i])
	}

	msg := make([]byte, total + len(data) * HEADER_SIZE)
	for i, filled := 0, 0; i < len(data); i++ {
		copy(msg[filled:], Uint32ToBytes(lengths[i]))
		filled += HEADER_SIZE
		copy(msg[filled:], data[i])
		filled += int(lengths[i])
	}

	return msg
}
