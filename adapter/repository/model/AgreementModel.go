package userRepoModel

import (
	agreementEntity "example_project/domain/entity/user/agreement"

	commonTime "example_project/infrastructure/tools/time"
)

type Agreement struct {
	Accepted     bool  `bson:"accepted"`
	AcceptedDate int64 `bson:"accepted_date"`
}

func AgreementToEntity(agreement *Agreement) (*agreementEntity.Agreement, error) {
	var acceptedDate *commonTime.Time
	if agreement.Accepted {
		acceptedDate = commonTime.FromUnixNano(agreement.AcceptedDate)
	}
	agreementEntity, err := agreementEntity.NewBuilder().
		Accepted(agreement.Accepted).
		AcceptedDate(acceptedDate).
		Build()
	if err != nil {
		return nil, err
	}

	return agreementEntity, nil
}

func AgreementToModel(agreement *agreementEntity.Agreement) *Agreement {
	if agreement.AcceptedDate() == nil {
		return &Agreement{
			Accepted:     agreement.IsAccepted(),
			AcceptedDate: 0,
		}
	}
	return &Agreement{
		Accepted:     agreement.IsAccepted(),
		AcceptedDate: agreement.AcceptedDate().UnixNano(),
	}
}
