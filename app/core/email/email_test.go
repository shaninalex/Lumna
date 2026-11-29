package email_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gitlab.com/shaninalex/lumna/app/core/email"
)

func TestEmail(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Email Suite")
}

var _ = Describe("parse email", func() {
	DescribeTable("rejects invalid format",
		func(value string, result bool) {
			_, err := email.New(value)
			Expect(err == nil).Should(Equal(result))
		},
		Entry("empty string", "", false),
		Entry("invalid email A", "invalid email", false),
		Entry("invalid email B", "invalid@", false),
		Entry("valid email", "valid@email.com", true),
		Entry("mixed case", "Valid@Email.com", true),
	)
})
