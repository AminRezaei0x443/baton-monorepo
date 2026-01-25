package types

// ValidateBasic is used for validating the packet
func (p LetterPacketData) ValidateBasic() error {

	// TODO: Validate the packet data

	return nil
}

// GetBytes is a helper for serialising
func (p LetterPacketData) GetBytes() ([]byte, error) {
	var modulePacket MailPacketData

	modulePacket.Packet = &MailPacketData_LetterPacket{&p}

	return modulePacket.Marshal()
}