package binary

// BinaryMessage 二进制消息
type BinaryMessage struct {
	OriginalPackLen int
	MsgID           uint32
	Data            []byte
	Flags           uint16
}

func (m *BinaryMessage) GetMsgID() uint32        { return m.MsgID }
func (m *BinaryMessage) GetData() []byte         { return m.Data }
func (m *BinaryMessage) GetOriginalPackLen() int { return m.OriginalPackLen }
func (m *BinaryMessage) GetFlags() uint16        { return m.Flags }
