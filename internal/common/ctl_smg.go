package common

func GetOpMsg(op_code byte) []byte {
	msg := make([]byte, 0, 1)
	msg[0] = op_code
	
	return msg
}

func GenCtlInfo(op_code byte) {
	msg = GetOpMsg(op_code)

}
