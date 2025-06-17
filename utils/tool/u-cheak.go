package tool

// CalculateChecksum  所有数据取异或的16进制数值  计算校验和/*
func CalculateChecksum(frame []byte) (c byte) {

	for _, b := range frame {
		c ^= b
	}

	return

}
