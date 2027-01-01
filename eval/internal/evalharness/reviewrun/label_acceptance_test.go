package reviewrun_test

import (
	"context"
	"io"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

var _ = Describe("A labelling agent", func() {
	ask := func(events string) (reviewrun.Answer, *labelBox, error) {
		box := &labelBox{events: events}
		b := newBlock(nil)
		answer, err := reviewrun.Label(context.Background(), b.settings, box, "WHICH PROBLEM", func(reviewrun.Limits) {})
		return answer, box, err
	}

	It("gets the prompt and nothing else, in a box without Coach, and no tools (R43)", func() {
		_, box, err := ask(`{"type":"result","subtype":"success","is_error":false,"result":"{\"finding\": \"f01\", \"problem\": null}"}` + "\n")
		Expect(err).NotTo(HaveOccurred())
		Expect(box.kind).To(Equal(reviewrun.Plain))
		Expect(box.stdin).To(Equal(token + "\nWHICH PROBLEM"))
		Expect(box.args).To(ContainElements("--tools", ""))
		Expect(box.args).NotTo(ContainElement("--resume"))
		Expect(box.put).To(BeZero())
		Expect(box.closed).To(BeTrue())
	})

	It("answers with its last text, untouched (R43)", func() {
		answer, _, err := ask(`{"type":"result","subtype":"success","is_error":false,"result":" {\"a\": 1}\n"}` + "\n")
		Expect(err).NotTo(HaveOccurred())
		Expect(answer.Text).To(Equal(" {\"a\": 1}\n"))
		Expect(answer.Exit.Reason).To(Equal("completed"))
	})

	DescribeTable("is asked again when it leaves no answer (R43)", func(events string) {
		_, _, err := ask(events)
		_, is := reviewrun.IsBroken(err)
		Expect(is).To(BeTrue())
	},
		Entry("it crashed", ""),
		Entry("it said nothing", `{"type":"result","subtype":"success","is_error":false,"result":" "}`+"\n"),
		Entry("it refused", `{"type":"result","subtype":"success","is_error":false,"stop_reason":"refusal","result":"No."}`+"\n"),
	)

	It("is a fault of the harness when the API fails, so that the call is made again (R43)", func() {
		_, _, err := ask(`{"type":"result","subtype":"success","is_error":true,"terminal_reason":"api_error","api_error_status":529}` + "\n")
		broken, is := reviewrun.IsBroken(err)
		Expect(is).To(BeTrue())
		Expect(broken.Reason).To(Equal("harness_error"))
	})
})

type labelBox struct {
	events, stdin string
	kind          reviewrun.Kind
	args          []string
	put           int
	closed        bool
}

func (b *labelBox) Open(_ context.Context, kind reviewrun.Kind) (reviewrun.Box, error) {
	b.kind = kind
	return b, nil
}
func (b *labelBox) Put(context.Context, string, []byte) error { b.put++; return nil }
func (b *labelBox) Get(context.Context, string) ([]byte, error) {
	return nil, nil
}
func (b *labelBox) Close() error { b.closed = true; return nil }
func (b *labelBox) Exec(_ context.Context, command reviewrun.Command) (reviewrun.ExitCode, error) {
	stdin, _ := io.ReadAll(command.Stdin)
	b.stdin, b.args = string(stdin), command.Args
	_, err := io.WriteString(command.Stdout, b.events)
	return reviewrun.ExitCode{Known: true}, err
}
