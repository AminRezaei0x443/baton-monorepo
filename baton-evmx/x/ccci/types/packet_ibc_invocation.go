package types

// ValidateBasic is used for validating the packet
func (p IbcInvocationPacketData) ValidateBasic() error {

	// TODO: Validate the packet data

	return nil
}

// GetBytes is a helper for serialising
func (p IbcInvocationPacketData) GetBytes() ([]byte, error) {
	var modulePacket CcciPacketData

	modulePacket.Packet = &CcciPacketData_IbcInvocationPacket{&p}

	return modulePacket.Marshal()
}
