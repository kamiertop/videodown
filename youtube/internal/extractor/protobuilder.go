// Package extractor Adapted from github.com/kkdai/youtube, commit 3876742b95fd1cd96f836f396c2d54be8912a297.
// Copyright (c) 2015 Evan Lin. MIT license: see LICENSE and THIRD_PARTY_NOTICES.md.
package extractor

import (
	"bytes"
	"encoding/base64"
	"net/url"
)

// ProtoBuilder 按 protobuf wire format 追加字段。
// 底层 bytes.Buffer 的写方法永不返回错误，所以这里的方法都不返回 error。
type ProtoBuilder struct {
	byteBuffer bytes.Buffer
}

func (pb *ProtoBuilder) ToBytes() []byte {
	return pb.byteBuffer.Bytes()
}

func (pb *ProtoBuilder) ToURLEncodedBase64() string {
	b64 := base64.URLEncoding.EncodeToString(pb.ToBytes())

	return url.QueryEscape(b64)
}

func (pb *ProtoBuilder) writeVarint(val int64) {
	if val == 0 {
		pb.byteBuffer.WriteByte(0)

		return
	}
	for {
		b := byte(val & 0x7F)
		val >>= 7
		if val != 0 {
			b |= 0x80
		}
		pb.byteBuffer.WriteByte(b)
		if val == 0 {
			break
		}
	}
}

func (pb *ProtoBuilder) field(field int, wireType byte) {
	pb.writeVarint(int64(field<<3) | int64(wireType&0x07))
}

func (pb *ProtoBuilder) Varint(field int, val int64) {
	pb.field(field, 0)
	pb.writeVarint(val)
}

func (pb *ProtoBuilder) String(field int, stringVal string) {
	pb.Bytes(field, []byte(stringVal))
}

func (pb *ProtoBuilder) Bytes(field int, bytesVal []byte) {
	pb.field(field, 2)
	pb.writeVarint(int64(len(bytesVal)))
	pb.byteBuffer.Write(bytesVal)
}
