package pcodecs

import (
	"math"

	"lux.network/codec"
	"lux.network/codec/linearcodec"
	"lux.network/codec/wrappers"
)

type Manager = codec.Manager
type LinearCodec = linearcodec.Codec
type Errs = wrappers.Errs

var ErrUnknownVersion = codec.ErrUnknownVersion

func NewLinearCodec() LinearCodec { return linearcodec.NewDefault() }
func NewDefaultManager() Manager  { return codec.NewDefaultManager() }
func NewMaxInt32Manager() Manager { return codec.NewManager(math.MaxInt32) }
