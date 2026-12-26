package cmd_test

import (
	"os"

	"github.com/aws-contrib/aws-aurora/cmd"
	"github.com/hashicorp/hcl/v2"
	"github.com/zclconf/go-cty/cty"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Config", func() {
	var config *cmd.Config

	BeforeEach(func() {
		config = &cmd.Config{}
	})

	Describe("UnmarshalText", func() {
		It("returns an error when aurora.hcl cannot resolve AWS credentials", func() {
			data, err := os.ReadFile("aurora.hcl")
			Expect(err).ToNot(HaveOccurred())
			Expect(config.UnmarshalText(data)).To(HaveOccurred())
		})

		It("unmarshals valid HCL with variables, functions, env, and migration", func() {
			Expect(os.Setenv("AURORA_TEST_HOST", "db.example.com")).To(Succeed())
			defer os.Unsetenv("AURORA_TEST_HOST")

			hclText := []byte(`
variable "host" {
  type    = string
  default = getenv("AURORA_TEST_HOST")
}

variable "secret" {
  type    = string
  default = urlescape("a/b?c")
}

env "local" {
  url = "postgres://user:${var.secret}@${var.host}:5432/app"
  migration {
    dir = "file://migrations"
  }
}
`)
			Expect(config.UnmarshalText(hclText)).To(Succeed())

			env := config.GetEnvironment("local")
			Expect(env).NotTo(BeNil())
			Expect(config.GetEnvironment("missing")).To(BeNil())

			url, err := env.GetURL()
			Expect(err).NotTo(HaveOccurred())
			Expect(url).To(Equal("postgres://user:a%2Fb%3Fc@db.example.com:5432/app"))

			dir, err := env.Migration.GetDir()
			Expect(err).NotTo(HaveOccurred())
			Expect(dir).To(Equal("file://migrations"))
		})

		It("returns an error when an env block omits migration", func() {
			hclText := []byte(`
env "local" {
  url = "postgres://localhost:5432/app"
}
`)
			Expect(config.UnmarshalText(hclText)).To(HaveOccurred())
		})

		It("returns an error for unsupported data types and invalid HCL", func() {
			Expect(config.UnmarshalText([]byte(`data "unknown" "x" {}`))).To(HaveOccurred())
			Expect(config.UnmarshalText([]byte(`not valid { hcl`))).To(HaveOccurred())
		})
	})

	Describe("Variable.Eval", func() {
		It("returns null when Default is nil", func() {
			v := &cmd.Variable{Name: "unset"}
			val, diags := v.Eval(&hcl.EvalContext{})
			Expect(diags).To(BeEmpty())
			Expect(val.IsNull()).To(BeTrue())
		})
	})

	Describe("GetValueMap", func() {
		It("handles null values", func() {
			m := cmd.GetValueMap(cty.NullVal(cty.DynamicPseudoType))
			Expect(m).NotTo(BeNil())
			Expect(m).To(BeEmpty())
		})
	})

	Describe("GetPath", func() {
		It("parses file:// URLs and rejects unsupported schemes", func() {
			p, err := cmd.GetPath("file://aurora.hcl")
			Expect(err).NotTo(HaveOccurred())
			Expect(p).To(Equal("aurora.hcl"))

			_, err = cmd.GetPath("http://example.com/aurora.hcl")
			Expect(err).To(HaveOccurred())
		})
	})
})
