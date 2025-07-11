package userEntityTest

import (
	"example_project/test/domain/entity/entityStub"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type UserAcceptTermsShould struct {
	suite.Suite
}

func TestUserAcceptTermsShould(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(UserAcceptTermsShould))
}

func (s *UserAcceptTermsShould) TestAcceptTerms_ValidAccept_UserIsAccepted() {
	user := entityStub.GetEmptyUser()

	actualAgreement, _ := user.Agreement()
	assert.NotNil(s.T(), actualAgreement)
	assert.Nil(s.T(), actualAgreement.AcceptedDate())

	user.AcceptTerms()

	actualAgreement, _ = user.Agreement()
	assert.NotNil(s.T(), actualAgreement)
	assert.NotNil(s.T(), actualAgreement.AcceptedDate())
	assert.True(s.T(), actualAgreement.IsAccepted())
}
