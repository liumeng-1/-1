package codec

type Message interface {
    GetMsgID() uint32
    GetData() []byte
	GetOriginalPackLen() int
	GetFlags() uint16
}

// Codec 编解码器接口
type Codec interface {

    NewMessage(data ...any) (Message, error)
    // Encode 将数据编码为字节流
    Encode(v Message) ([]byte, error)
    
    // Decode 将字节流解码为消息
    Decode(data []byte) (Message, error)
    
    // GetHeaderSize 获取消息头长度
    GetHeaderSize() int
}
