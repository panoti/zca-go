package msgsync

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/klauspost/compress/zstd"

	"github.com/panoti/zca-go/model"
)

// maxUnpacked is a limit for one part, against data that unpacks to far more than any phone holds.
const maxUnpacked = 256 << 20

var errMalformed = errors.New("zalo: the phone's data is cut off or damaged")

// Parts splits a file of the phone: each part has its length in front.
func Parts(file []byte) ([][]byte, error) {
	var parts [][]byte
	for len(file) >= 4 {
		size := uint64(binary.LittleEndian.Uint32(file))
		if file = file[4:]; size > uint64(len(file)) {
			return nil, errMalformed
		}
		parts, file = append(parts, file[:size]), file[size:]
	}
	return parts, nil
}

// Unpack decompresses a decrypted part.
func Unpack(data []byte) ([]byte, error) {
	decoder, err := zstd.NewReader(nil, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(maxUnpacked))
	if err != nil {
		return nil, err
	}
	defer decoder.Close()
	return decoder.DecodeAll(data, nil)
}

// Conversation is a chat on the phone. ID is not the usual one: DecryptGlobalID has that.
type Conversation struct {
	ID            string
	IsGroup       bool
	RespondedByMe bool
	LastTS        model.Timestamp
	LastMsgID     model.ID
	LastCliMsgID  model.ID
}

// Partition is what Zalo calls the chat in requests and answers.
func (c Conversation) Partition() string {
	if c.IsGroup {
		return "group/" + c.ID
	}
	return "oneone/" + c.ID
}

// Message is a message on the phone. SenderID is of the same kind as Conversation.ID, also those in Meta.
type Message struct {
	SenderID string
	CliMsgID model.ID
	Status   int
	Type     int
	TS       model.Timestamp
	MsgID    model.ID
	Content  string
	Meta     Meta
}

// Meta is what a message has besides its text.
type Meta struct {
	Attachments []Attachment
	Mentions    []Mention
	Quote       *Quote
	TTL         int64
}

// Attachment describes a photo, a file, a link...
type Attachment struct {
	Type, ExtInfo, Action, Params, Title, Href, Thumb, Description string
	CatID, ID, ChildNumber                                         int64
}

// Mention of somebody in a group. UID is "-1" for everyone.
type Mention struct {
	UID            string
	Pos, Len, Type int
}

// Quote is the message that is replied to.
type Quote struct {
	Attach, OwnerID, FromName, Text string
	TS                              model.Timestamp
	CliMsgID, MsgID                 model.ID
	CliMsgType, TTL                 int64
}

// ReadConversations reads an unpacked list of chats.
func ReadConversations(data []byte) (list []Conversation, err error) {
	err = readFields(data, func(chunk field) error {
		if chunk.number != 2 {
			return nil
		}
		var c Conversation
		err := readFields(chunk.bytes, func(f field) error {
			switch f.number {
			case 1:
				c.ID = string(f.bytes)
			case 2:
				c.IsGroup = f.value == 2
			case 3:
				c.RespondedByMe = f.value != 0
			case 4:
				c.LastTS = f.timestamp()
			case 5:
				c.LastMsgID = f.id()
			case 6:
				c.LastCliMsgID = f.id()
			}
			return nil
		})
		list = append(list, c)
		return err
	})
	return list, err
}

// ReadMessages reads an unpacked list of messages. The keys are the partitions of the chats.
func ReadMessages(data []byte) (map[string][]Message, error) {
	all := map[string][]Message{}
	err := readFields(data, func(chunk field) error {
		if chunk.number != 2 {
			return nil
		}
		var partition string
		var list []Message
		err := readFields(chunk.bytes, func(f field) error {
			switch f.number {
			case 1:
				partition = string(f.bytes)
			case 2:
				m, err := readMessage(f.bytes)
				list = append(list, m)
				return err
			}
			return nil
		})
		all[partition] = append(all[partition], list...)
		return err
	})
	return all, err
}

func readMessage(data []byte) (m Message, err error) {
	err = readFields(data, func(f field) (err error) {
		switch f.number {
		case 1:
			m.SenderID = string(f.bytes)
		case 2:
			m.CliMsgID = f.id()
		case 3:
			m.Status = int(f.value)
		case 4:
			m.Type = int(int32(f.value))
		case 5:
			m.TS = f.timestamp()
		case 6:
			m.MsgID = f.id()
		case 7:
			m.Content = string(f.bytes)
		case 8:
			m.Meta, err = readMeta(f.bytes)
		}
		return err
	})
	return m, err
}

func readMeta(data []byte) (m Meta, err error) {
	err = readFields(data, func(f field) error {
		switch f.number {
		case 1:
			a, err := readAttachment(f.bytes)
			m.Attachments = append(m.Attachments, a)
			return err
		case 2:
			var mention Mention
			err := readFields(f.bytes, func(f field) error {
				switch f.number {
				case 1:
					mention.UID = string(f.bytes)
				case 2:
					mention.Pos = int(int32(f.value))
				case 3:
					mention.Len = int(int32(f.value))
				case 4:
					mention.Type = int(int32(f.value))
				}
				return nil
			})
			m.Mentions = append(m.Mentions, mention)
			return err
		case 4:
			q, err := readQuote(f.bytes)
			m.Quote = &q
			return err
		case 6:
			m.TTL = int64(f.value)
		}
		return nil
	})
	return m, err
}

func readAttachment(data []byte) (a Attachment, err error) {
	texts := map[uint64]*string{
		1: &a.Type, 2: &a.ExtInfo, 3: &a.Action, 4: &a.Params, 5: &a.Title, 6: &a.Href, 7: &a.Thumb, 8: &a.Description,
	}
	numbers := map[uint64]*int64{9: &a.CatID, 10: &a.ID, 11: &a.ChildNumber}
	err = readFields(data, func(f field) error {
		if text := texts[f.number]; text != nil {
			*text = string(f.bytes)
		} else if number := numbers[f.number]; number != nil {
			*number = int64(int32(f.value))
		}
		return nil
	})
	return a, err
}

func readQuote(data []byte) (q Quote, err error) {
	err = readFields(data, func(f field) error {
		switch f.number {
		case 1:
			q.Attach = string(f.bytes)
		case 2:
			q.OwnerID = string(f.bytes)
		case 3:
			q.TS = f.timestamp()
		case 4:
			q.FromName = string(f.bytes)
		case 5:
			q.CliMsgID = f.id()
		case 6:
			q.MsgID = f.id()
		case 7:
			q.Text = string(f.bytes)
		case 8:
			q.CliMsgType = int64(int32(f.value))
		case 9:
			q.TTL = int64(f.value)
		}
		return nil
	})
	return q, err
}

// field of a Protocol Buffers message: a number in value, or anything else in bytes.
type field struct {
	number uint64
	value  uint64
	bytes  []byte
}

// id is empty for 0, which means that the phone doesn't know it.
func (f field) id() model.ID {
	if text := string(f.bytes); text != "" && text != "0" && strings.Trim(text, "0123456789") == "" {
		return model.ID(text)
	}
	if f.value == 0 || f.value > math.MaxInt64 {
		return ""
	}
	return model.ID(strconv.FormatUint(f.value, 10))
}

func (f field) timestamp() model.Timestamp { return model.Timestamp(strconv.FormatUint(f.value, 10)) }

// readFields calls each for every field.
func readFields(data []byte, each func(field) error) error {
	number := func() (uint64, error) {
		value, size := binary.Uvarint(data)
		if size <= 0 {
			return 0, errMalformed
		}
		data = data[size:]
		return value, nil
	}
	take := func(size uint64) ([]byte, error) {
		if size > uint64(len(data)) {
			return nil, io.ErrUnexpectedEOF
		}
		part := data[:size]
		data = data[size:]
		return part, nil
	}
	for len(data) > 0 {
		tag, err := number()
		if err != nil {
			return err
		}
		f := field{number: tag >> 3}
		switch tag & 7 {
		case 0:
			f.value, err = number()
		case 1:
			f.bytes, err = take(8)
		case 2:
			var size uint64
			if size, err = number(); err == nil {
				f.bytes, err = take(size)
			}
		case 5:
			f.bytes, err = take(4)
		default:
			err = errMalformed
		}
		if err != nil {
			return errMalformed
		}
		if err := each(f); err != nil {
			return err
		}
	}
	return nil
}
