package main

import (
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/transform"
)

// EncodedMessage は各エンコード済みメッセージが実装する共通インターフェースです。
type EncodedMessage interface {
	Format() (encodingName string, text string)
}

// SJISMessage は Shift-JIS エンコードされた日本語メッセージを表します。
type SJISMessage []byte

// EUCJPMessage は EUC-JP エンコードされた日本語メッセージを表します。
type EUCJPMessage []byte

// UTF8Message は UTF-8 エンコードされた日本語メッセージを表します。
type UTF8Message []byte

func mustEncode(enc transform.Transformer, plainUTF8 string) []byte {
	out, _, err := transform.Bytes(enc, []byte(plainUTF8))
	if err != nil {
		return []byte(plainUTF8)
	}
	return out
}

func mustDecodeToUTF8(dec transform.Transformer, encoded []byte) string {
	out, _, err := transform.Bytes(dec, encoded)
	if err != nil {
		return string(encoded)
	}
	return string(out)
}

// NewSJISMessage は同一の日本語平文を Shift-JIS バイト列に変換して返します。
func NewSJISMessage(plainUTF8 string) SJISMessage {
	return SJISMessage(mustEncode(japanese.ShiftJIS.NewEncoder(), plainUTF8))
}

// NewEUCJPMessage は同一の日本語平文を EUC-JP バイト列に変換して返します。
func NewEUCJPMessage(plainUTF8 string) EUCJPMessage {
	return EUCJPMessage(mustEncode(japanese.EUCJP.NewEncoder(), plainUTF8))
}

// NewUTF8Message は同一の日本語平文を UTF-8 バイト列に変換して返します。
func NewUTF8Message(plainUTF8 string) UTF8Message {
	return UTF8Message([]byte(plainUTF8))
}

func (msg SJISMessage) Format() (encodingName string, text string) {
	//decoded := mustDecodeToUTF8(japanese.ShiftJIS.NewDecoder(), []byte(msg))
	//return "Shift-JIS", decoded
	return "Shift-JIS", string(msg) //わざと文字化けを起こす
}

func (msg EUCJPMessage) Format() (encodingName string, text string) {
	//decoded := mustDecodeToUTF8(japanese.EUCJP.NewDecoder(), []byte(msg))
	//return "EUC-JP", decoded
	return "EUC-JP", string(msg) //わざと文字化けを起こす
}

func (msg UTF8Message) Format() (encodingName string, text string) {
	//return "UTF-8", string(msg)
	return "UTF-8", string(msg) //わざと文字化けを起こす
}
