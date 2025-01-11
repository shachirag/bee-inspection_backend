package dealer

import "go.mongodb.org/mongo-driver/bson/primitive"

type AcceptRejectInvitationReqDto struct {
	RequestId primitive.ObjectID `json:"requestId" bson:"requestId"`
	Role      string             `json:"role" bson:"role"`
	Status    string             `json:"status" bson:"status"`
}

type AcceptRejectInvitationResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
