package spec

import (
	spec "example_project/domain/entity/user/spec"
	"testing"

	"example_project/infrastructure/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type UserRoleShould struct {
	suite.Suite
}

func TestUserRoleShould(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(UserRoleShould))
}

func (s *UserRoleShould) TestOf_EmptyAction_ReturnError() {
	method, err := spec.UserRoles.Of("")

	assert.Empty(s.T(), method)
	require.True(s.T(), errors.EqualByCode(err, spec.UnsupportedUserRoleErrorCode))
}

func (s *UserRoleShould) TestOf_InvalidAction_ReturnError() {
	method, err := spec.UserRoles.Of("wrong_method")

	assert.Empty(s.T(), method)
	require.True(s.T(), errors.EqualByCode(err, spec.UnsupportedUserRoleErrorCode))
}

func (s *UserRoleShould) TestOf_ValidActionStr_ReturnAction() {
	validActions := []string{
		spec.UserRoles.Customer().String(),
		spec.UserRoles.StaffMember().String(),
	}

	for _, validAction := range validActions {
		actualAction, err := spec.UserRoles.Of(validAction)

		assert.NoError(s.T(), err)
		require.Equal(s.T(), validAction, actualAction.String())
	}
}
