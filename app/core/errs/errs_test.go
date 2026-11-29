package errs_test

import (
	"errors"
	"fmt"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gitlab.com/shaninalex/lumna/app/core/errs"
)

func TestErrs(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Errs Suite")
}

var (
	errTestNotFound = errs.Define(errs.KindNotFound, "TEST_NOT_FOUND", "thing not found")
	errTestInternal = errs.Define(errs.KindInternal, "TEST_INTERNAL", "storage failed")
)

var _ = Describe("PublicOf", func() {
	cause := errors.New("sql: no rows")

	DescribeTable("returns only what a user may see",
		func(err error, code, msg string) {
			p := errs.PublicOf(err)
			Expect(p.Code).To(Equal(code))
			Expect(p.Message).To(Equal(msg))
			Expect(p.Message).NotTo(ContainSubstring("sql"), "cause leaked to the public message")
		},
		Entry("def returned as is", errTestNotFound, "TEST_NOT_FOUND", "thing not found"),
		Entry("wrapped cause stays hidden", errTestNotFound.Wrap(cause), "TEST_NOT_FOUND", "thing not found"),
		Entry("behind fmt.Errorf", fmt.Errorf("tracker.Get: %w", errTestNotFound.Wrap(cause)), "TEST_NOT_FOUND", "thing not found"),
		Entry("internal def is hidden", errTestInternal.Wrap(cause), "INTERNAL", "internal error"),
		Entry("unclassified is internal", cause, "INTERNAL", "internal error"),
		Entry("outermost wins", errTestInternal.Wrap(errTestNotFound), "INTERNAL", "internal error"),
	)
})

var _ = Describe("Occurrences", func() {
	a := errTestNotFound.Wrap(errors.New("cause a"))
	b := errTestNotFound.Wrap(errors.New("cause b"))

	It("match their Def with errors.Is", func() {
		Expect(errors.Is(a, errTestNotFound)).To(BeTrue())
		Expect(errors.Is(fmt.Errorf("ctx: %w", b), errTestNotFound)).To(BeTrue())
	})

	It("do not share state", func() {
		Expect(a.Error()).NotTo(ContainSubstring("cause b"))
	})

	It("show the cause in Error() for the log", func() {
		Expect(a.Error()).To(ContainSubstring("cause a"))
	})
})

var _ = Describe("Define", func() {
	It("panics on a duplicate code", func() {
		errs.Define(errs.KindConflict, "TEST_DUPLICATE", "first")
		Expect(func() {
			errs.Define(errs.KindConflict, "TEST_DUPLICATE", "second")
		}).To(Panic())
	})
})
