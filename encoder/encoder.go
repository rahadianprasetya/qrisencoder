package encoder

import (
	"strings"

	"github.com/rahadianprasetya/qrisencoder/internal/util"
)

type Encoder struct {
	sb             *strings.Builder
	sbSub          *strings.Builder
	idWithSub      string
	sbInnerSub     *strings.Builder
	idWithInnerSub string
}

func New() *Encoder {
	return &Encoder{
		sb: &strings.Builder{},
	}
}

func (e *Encoder) AddTag(id, data string) {
	e.sb.WriteString(id)
	e.sb.WriteString(util.Pad2(len(data)))
	e.sb.WriteString(data)
}

func (e *Encoder) PrepareSub(id string) {
	e.sbSub = &strings.Builder{}
	e.idWithSub = id
}

func (e *Encoder) AddSubTag(id, data string) {
	e.sbSub.WriteString(id)
	e.sbSub.WriteString(util.Pad2(len(data)))
	e.sbSub.WriteString(data)
}

func (e *Encoder) PrepareInnerSub(id string) {
	e.sbInnerSub = &strings.Builder{}
	e.idWithInnerSub = id
}

func (e *Encoder) AddInnerSubTag(id, data string) {
	e.sbInnerSub.WriteString(id)
	e.sbInnerSub.WriteString(util.Pad2(len(data)))
	e.sbInnerSub.WriteString(data)
}

func (e *Encoder) FinishInnerSub() {
	inner := e.sbInnerSub.String()
	e.sbSub.WriteString(e.idWithInnerSub)
	e.sbSub.WriteString(util.Pad2(len(inner)))
	e.sbSub.WriteString(inner)

	e.sbInnerSub = nil
	e.idWithInnerSub = ""
}

func (e *Encoder) FinishSub() {
	sub := e.sbSub.String()
	e.sb.WriteString(e.idWithSub)
	e.sb.WriteString(util.Pad2(len(sub)))
	e.sb.WriteString(sub)

	e.sbSub = nil
	e.idWithSub = ""
}

func (e *Encoder) String() string {
	return e.sb.String()
}

