package data 


const (
	OpcodeDispatch        = 0
	OpcodeHeartbeat       = 1
	OpcodeIdentify        = 2
	OpcodePresenceUpdate  = 3
	OpcodeVoiceStateUpdate = 4
	OpcodeResume          = 6
	OpcodeRequestGuildMembers = 8
	OpcodeInvalidSession  = 9
	OpcodeHello           = 10
	OpcodeHeartbeatACK    = 11
	OpcodeRequestSoundboardSounds = 31
	OpcodeRequestChannelInfo = 43
)

const (
	// Gateway Close Event Codes
	GatewayCloseUnknownError          = 4000
	GatewayCloseUnknownOpcode         = 4001
	GatewayCloseDecodeError           = 4002
	GatewayCloseNotAuthenticated      = 4003
	GatewayCloseAuthenticationFailed  = 4004
	GatewayCloseAlreadyAuthenticated  = 4005
	GatewayCloseInvalidSeq            = 4007
	GatewayCloseRateLimited           = 4008
	GatewayCloseSessionTimedOut       = 4009
	GatewayCloseInvalidShard          = 4010
	GatewayCloseShardingRequired      = 4011
	GatewayCloseInvalidAPIVersion     = 4012
	GatewayCloseInvalidIntent         = 4013
	GatewayCloseDisallowedIntent      = 4014
)

const (
	// Voice Opcodes
	VoiceOpcodeIdentify        = 0
	VoiceOpcodeSelectProtocol  = 1
	VoiceOpcodeReady           = 2
	VoiceOpcodeHeartbeat       = 3
	VoiceOpcodeSessionDescription = 4
	VoiceOpcodeSpeaking        = 5
	VoiceOpcodeHeartbeatACK    = 6
	VoiceOpcodeResume          = 7
	VoiceOpcodeHello           = 8
	VoiceOpcodeResumed         = 9
	VoiceOpcodeClientsConnect  = 11
	VoiceOpcodeClientsDisconnect = 13
	VoiceOpcodeDAVEPrepareTransition = 21
	VoiceOpcodeDAVEExecuteTransition = 22
	VoiceOpcodeeDAVETransitionReady = 23
	VoiceOpcodeDAVEPrepareEpoch     = 24
	VoiceOpcodeDAVEMLSExternalSender = 25
	VoiceOpcodeDAVEMLSKeyPackage = 26
	VoiceOpcodeDAVEMLSProposals = 27
	VoiceOpcodeDAVEMLSCommitWelcome = 28
	VoiceOpcodeDAVEMLSAnnounceCommitTransition = 29
	VoiceOpcodeDAVEMLSWelcome = 30
	VoiceOpcodeDAVEMLSInvalidCommitWelcome = 31
)

const (
	// Voice Close Event Codes
	VoiceCloseUnknownError          = 4001
	VoiceCloseFailedToDecodePayload = 4002
	VoiceCloseNotAuthenticated      = 4003
	VoiceCloseAuthenticationFailed  = 4004
	VoiceCloseAlreadyAuthenticated  = 4005
	VoiceCloseSessionNoLongerValid   = 4006
	VoiceCloseInvalidSeq            = 4007
	VoiceCloseRateLimited           = 4008
	VoiceCloseSessionTimedOut       = 4009
	VoiceCloseServerNotFound        = 4011
	VoiceCloseUnknownProtocol        = 4012
	VoiceCloseDisconnected            = 4014
	VoiceCloseServerCrashed            = 4015
	VoiceCloseUnknownEncryptionMode   = 4016
	VoiceCloseE2EEDAVEProtocolRequired = 4017
	VoiceCloseBadRequest               = 4020
	VoiceCloseDisconnectedRateLimited  = 4021
	VoiceCloseDisconnectedCallTerminated = 4022
)

