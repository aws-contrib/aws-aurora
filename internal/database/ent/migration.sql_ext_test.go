package ent_test

import (
	"context"
	"fmt"
	"time"

	"github.com/aws-contrib/aws-aurora/internal/database/ent"
	"github.com/jackc/pgx/v5"

	. "github.com/aws-contrib/aws-aurora/internal/database/ent/fake"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("MigrationRepository", func() {
	var repository *ent.MigrationRepository

	BeforeEach(func(ctx SpecContext) {
		repository = &ent.MigrationRepository{
			Gateway:    NewFakeGateway(),
			FileSystem: NewFakeFileSystem(),
		}
	})

	Describe("LockMigration & UnlockMigration", func() {
		It("acquires and releases the migration lock", func(ctx SpecContext) {
			Expect(repository.LockMigration(ctx, &ent.LockMigrationParams{Timeout: time.Second})).To(Succeed())
			Expect(repository.UnlockMigration(ctx)).To(Succeed())
		})

		It("returns a timeout error when lock stays held past Timeout", func(ctx SpecContext) {
			gateway := repository.Gateway.(*FakeGateway)
			gateway.ExecInsertLockReturns(&ent.Error{Code: ent.ErrCodeUniqueViolation})

			err := repository.LockMigration(ctx, &ent.LockMigrationParams{Timeout: 30 * time.Millisecond})
			Expect(err).To(MatchError(ContainSubstring("timeout while waiting for lock")))
		})

		It("returns ctx.Err() when context is canceled while waiting for lock", func() {
			gateway := repository.Gateway.(*FakeGateway)
			gateway.ExecInsertLockReturns(&ent.Error{Code: ent.ErrCodeUniqueViolation})

			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
			defer cancel()

			err := repository.LockMigration(ctx, &ent.LockMigrationParams{Timeout: 10 * time.Second})
			Expect(err).To(MatchError(context.DeadlineExceeded))
		})

		It("propagates non-unique-violation errors immediately", func(ctx SpecContext) {
			gateway := repository.Gateway.(*FakeGateway)
			gateway.ExecInsertLockReturns(fmt.Errorf("connection lost"))

			err := repository.LockMigration(ctx, &ent.LockMigrationParams{Timeout: time.Second})
			Expect(err).To(MatchError("connection lost"))
		})
	})

	Describe("Errors and WaitJob cancellation", func() {
		It("checks IsErrorNotFound and IsErrorCode", func() {
			Expect(ent.IsErrorNotFound(fmt.Errorf("wrapped: %w", pgx.ErrNoRows))).To(BeTrue())
			Expect(ent.IsErrorNotFound(fmt.Errorf("other"))).To(BeFalse())
			Expect(ent.IsErrorCode(&ent.Error{Code: ent.ErrCodeUniqueViolation}, ent.ErrCodeUniqueViolation)).To(BeTrue())
			Expect(ent.IsErrorCode(fmt.Errorf("other"), ent.ErrCodeUniqueViolation)).To(BeFalse())
		})

		It("WaitJob aborts when context is canceled", func() {
			gateway := repository.Gateway.(*FakeGateway)
			job := NewFakeJob()
			job.Status = "processing"
			gateway.GetJobReturns(job, nil)

			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
			defer cancel()

			jobRepo := &ent.JobRepository{Gateway: gateway}
			_, err := jobRepo.WaitJob(ctx, &ent.WaitJobParams{JobID: job.JobID})
			Expect(err).To(MatchError(context.DeadlineExceeded))
		})
	})

	Describe("ApplyMigration", func() {
		var params *ent.ApplyMigrationParams

		BeforeEach(func() {
			params = &ent.ApplyMigrationParams{}
			params.Migration = NewFakeMigration()
		})

		It("applies a revision", func(ctx SpecContext) {
			Expect(repository.ApplyMigration(ctx, params)).To(Succeed())
		})

		ItReturnsError := func(msg string) {
			It("returns an error", func(ctx SpecContext) {
				Expect(repository.ApplyMigration(ctx, params)).To(MatchError(msg))
			})
		}

		When("the gateway fails", func() {
			When("the upsert revision fails", func() {
				BeforeEach(func() {
					gateway := repository.Gateway.(*FakeGateway)
					gateway.UpsertRevisionReturns(nil, fmt.Errorf("oh no"))
				})

				ItReturnsError("oh no")
			})

			When("the execute revision fails", func() {
				BeforeEach(func() {
					row := &FakeRow{}
					row.ScanReturns(fmt.Errorf("oh no"))

					tx := repository.Gateway.(*FakeGateway).Database().(*FakeDBTX)
					tx.QueryRowReturns(row)
				})

				It("does not return an error", func(ctx SpecContext) {
					Expect(repository.ApplyMigration(ctx, params)).To(Succeed())
					Expect(params.Migration.Revision.Error).NotTo(BeNil())
					Expect(*params.Migration.Revision.Error).To(Equal("oh no"))
				})
			})

			When("the update revision fails", func() {
				BeforeEach(func() {
					gateway := repository.Gateway.(*FakeGateway)
					gateway.ExecUpdateRevisionReturns(fmt.Errorf("oh no"))
				})

				ItReturnsError("oh no")
			})

			When("the job is not found", func() {
				BeforeEach(func() {
					gateway := repository.Gateway.(*FakeGateway)
					gateway.GetJobReturns(nil, ent.ErrNoRows)
				})

				It("applies a revision", func(ctx SpecContext) {
					Expect(repository.ApplyMigration(ctx, params)).To(Succeed())
					Expect(params.Migration.Revision.Error).To(BeNil())
				})
			})

			When("the job waiting fails", func() {
				BeforeEach(func() {
					gateway := repository.Gateway.(*FakeGateway)
					gateway.GetJobReturns(nil, fmt.Errorf("oh no"))
				})

				It("does not return an error", func(ctx SpecContext) {
					Expect(repository.ApplyMigration(ctx, params)).To(Succeed())
					Expect(params.Migration.Revision.Error).NotTo(BeNil())
					Expect(*params.Migration.Revision.Error).To(Equal("oh no"))
				})
			})

			When("the job fails", func() {
				BeforeEach(func() {
					err := "oh no"
					entity := NewFakeJob()
					entity.Status = "failed"
					entity.Details = &err

					gateway := repository.Gateway.(*FakeGateway)
					gateway.GetJobReturns(entity, nil)
				})

				It("does not return an error", func(ctx SpecContext) {
					Expect(repository.ApplyMigration(ctx, params)).To(Succeed())
					Expect(params.Migration.Revision.Error).NotTo(BeNil())
					Expect(*params.Migration.Revision.Error).To(Equal("oh no"))
				})
			})
		})
	})

	Describe("ListMigrations", func() {
		var params *ent.ListMigrationsParams

		BeforeEach(func() {
			params = &ent.ListMigrationsParams{}
		})

		It("list the migrations", func(ctx SpecContext) {
			migrations, err := repository.ListMigrations(ctx, params)
			Expect(err).NotTo(HaveOccurred())
			Expect(migrations).NotTo(BeEmpty())
		})

		ItReturnsError := func(msg string) {
			It("returns an error", func(ctx SpecContext) {
				migrations, err := repository.ListMigrations(ctx, params)
				Expect(err).To(MatchError(msg))
				Expect(migrations).To(BeEmpty())
			})
		}

		When("the file system fails", func() {
			BeforeEach(func() {
				fs := repository.FileSystem.(*FakeFileSystem)
				fs.GlobReturns(nil, fmt.Errorf("oh no"))
			})

			ItReturnsError("oh no")
		})

		When("the file system fails", func() {
			BeforeEach(func() {
				fs := repository.FileSystem.(*FakeFileSystem)
				fs.ReadFileReturns(nil, fmt.Errorf("oh no"))
			})

			ItReturnsError("oh no")
		})

		When("the gateway fails", func() {
			BeforeEach(func() {
				gateway := repository.Gateway.(*FakeGateway)
				gateway.GetRevisionReturns(nil, fmt.Errorf("oh no"))
			})

			ItReturnsError("oh no")
		})
	})
})
