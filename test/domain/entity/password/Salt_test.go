package passwordEntityTest

import (
	passwordEntity "example_project/domain/entity/user/password"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type SaltShould struct {
	suite.Suite
}

func TestSaltShould(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(SaltShould))
}

func (s *SaltShould) TestNewSalt_ReturnSalt() {
	salt := passwordEntity.NewSalt()
	assert.NotEmpty(s.T(), salt)
}

func (s *SaltShould) TestSaltFrom_EmptySalt_ReturnError() {
	salt, err := passwordEntity.SaltFrom("")

	assert.Empty(s.T(), salt)
	assert.ErrorIs(s.T(), err, passwordEntity.ErrShortSalt)
}

func (s *SaltShould) TestSaltFrom_ShortSalt_ReturnError() {
	salt, err := passwordEntity.SaltFrom("1234")

	assert.Empty(s.T(), salt)
	assert.ErrorIs(s.T(), err, passwordEntity.ErrShortSalt)
}

func (s *SaltShould) TestSaltFrom_ValidSalt_ReturnSalt() {
	expectedSalt := "123456"

	salt, err := passwordEntity.SaltFrom(expectedSalt)

	assert.EqualValues(s.T(), expectedSalt, salt)
	assert.NoError(s.T(), err)
}
