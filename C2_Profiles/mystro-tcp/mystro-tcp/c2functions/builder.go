package c2functions

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"

	c2structs "github.com/middleman1337/mystro-container/c2_structs"
	"github.com/middleman1337/mystro-container/logging"
	"github.com/middleman1337/mystro-container/utils/sharedStructs"
)

const version = "0.0.1"

// agentPort reads the port the agent waits on out of the parameters of the
// message.
func agentPort(message *c2structs.C2Parameters) (int, error) {
	value, err := message.GetNumberArg("port")
	if err != nil {
		return 0, err
	}
	port := int(value)
	if port < 1 || port > 65535 {
		return 0, fmt.Errorf("the port of the agent is %d, a port of the tcp range is expected", port)
	}
	return port, nil
}

// agentLocalhostOnly reads the choice of the agent about the loopback out of
// the parameters of the message.
func agentLocalhostOnly(message *c2structs.C2Parameters) (bool, error) {
	value, err := message.GetBooleanArg("localhost_only")
	if err != nil {
		return false, err
	}
	return value, nil
}

var tcpc2definition = c2structs.C2Profile{
	Name:             "tcp",
	Author:           "@its_a_feature_",
	Description:      fmt.Sprintf("Carries the messages of the agent over a raw tcp socket, the agent waits for a peer. Version: %s", version),
	IsP2p:            true,
	IsServerRouted:   true,
	SemVer:           version,
	ServerBinaryPath: filepath.Join(".", "mystro-tcp", "c2_code", "mystro_tcp_server"),
	ConfigCheckFunction: func(ctx context.Context, message c2structs.C2ConfigCheckMessage) c2structs.C2ConfigCheckMessageResponse {
		response := c2structs.C2ConfigCheckMessageResponse{Success: true}
		port, err := agentPort(&message.C2Parameters)
		if err != nil {
			response.Success = false
			response.Error = err.Error()
			return response
		}
		localhostOnly, err := agentLocalhostOnly(&message.C2Parameters)
		if err != nil {
			response.Success = false
			response.Error = err.Error()
			return response
		}
		if localhostOnly {
			response.Message = fmt.Sprintf("The agent waits on port %d of the loopback, only a peer on the host reaches it.", port)
			response.RestartInternalServer = true
			return response
		}
		response.Message = fmt.Sprintf("The agent waits on port %d for a peer that dials it.", port)
		response.RestartInternalServer = true
		return response
	},
	GetRedirectorRulesFunction: func(ctx context.Context, message c2structs.C2GetRedirectorRuleMessage) c2structs.C2GetRedirectorRuleMessageResponse {
		response := c2structs.C2GetRedirectorRuleMessageResponse{Success: true}
		port, err := agentPort(&message.C2Parameters)
		if err != nil {
			response.Success = false
			response.Error = err.Error()
			return response
		}
		output := "########################################\n"
		output += "## the tcp profile does not pass the edge of the estate\n"
		output += "## the agent waits for a peer, the peer dials the agent\n"
		output += fmt.Sprintf("port %d\n", port)
		response.Message = output
		return response
	},
	OPSECCheckFunction: func(ctx context.Context, message c2structs.C2OPSECMessage) c2structs.C2OPSECMessageResponse {
		response := c2structs.C2OPSECMessageResponse{Success: true}
		response.Message = "The traffic of the agent is a raw tcp stream, it carries no header of a web protocol."
		return response
	},
	GetIOCFunction: func(ctx context.Context, message c2structs.C2GetIOCMessage) c2structs.C2GetIOCMessageResponse {
		response := c2structs.C2GetIOCMessageResponse{Success: true}
		port, err := agentPort(&message.C2Parameters)
		if err != nil {
			response.Success = false
			response.Error = err.Error()
			return response
		}
		response.IOCs = append(response.IOCs, c2structs.IOC{Type: "port", IOC: strconv.Itoa(port)})
		return response
	},
	SampleMessageFunction: func(ctx context.Context, message c2structs.C2SampleMessageMessage) c2structs.C2SampleMessageResponse {
		response := c2structs.C2SampleMessageResponse{Success: true}
		port, err := agentPort(&message.C2Parameters)
		if err != nil {
			response.Success = false
			response.Error = err.Error()
			return response
		}
		response.Message = fmt.Sprintf("The first frame of the agent is four bytes of the size, four bytes of the number of the frames and four bytes of the number of the frame, all of them big endian.\nThe agent waits on port %d.", port)
		return response
	},
	HostFileFunction: func(ctx context.Context, message c2structs.C2HostFilesMessage) c2structs.C2HostFilesMessageResponse {
		return c2structs.C2HostFilesMessageResponse{
			Success:               false,
			RestartInternalServer: false,
			Error:                 "the tcp profile carries no file",
		}
	},
	OnContainerStartFunction: func(ctx context.Context, message sharedStructs.ContainerOnStartMessage) sharedStructs.ContainerOnStartMessageResponse {
		response := sharedStructs.ContainerOnStartMessageResponse{}
		logging.LogInfo("called onStart function", "operation", message.OperationName)
		response.RestartInternalServer = true
		return response
	},
}

var tcpc2parameters = []c2structs.C2Parameter{
	{
		Name:          "port",
		Description:   "The port the agent waits on for a peer",
		DefaultValue:  4444,
		ParameterType: c2structs.C2_PARAMETER_TYPE_NUMBER,
		FormatString:  "[0-65535]{1}",
		Randomize:     true,
		Required:      false,
	},
	{
		Name:          "localhost_only",
		Description:   "The agent waits on the loopback of the host only",
		DefaultValue:  false,
		ParameterType: c2structs.C2_PARAMETER_TYPE_BOOLEAN,
		Required:      false,
	},
	{
		Name:          "killdate",
		Description:   "Kill Date for the agent to stop running",
		DefaultValue:  365,
		ParameterType: c2structs.C2_PARAMETER_TYPE_DATE,
		Required:      false,
	},
	{
		Name:          "callback_interval",
		Description:   "Seconds between two questions for tasking",
		DefaultValue:  10,
		ParameterType: c2structs.C2_PARAMETER_TYPE_NUMBER,
		Required:      false,
		VerifierRegex: "^[0-9]+$",
	},
	{
		Name:          "encrypted_exchange_check",
		Description:   "Perform Key Exchange",
		DefaultValue:  true,
		ParameterType: c2structs.C2_PARAMETER_TYPE_BOOLEAN,
		Required:      false,
	},
	{
		Name:          "AESPSK",
		Description:   "Encryption Type",
		DefaultValue:  "aes256_hmac",
		ParameterType: c2structs.C2_PARAMETER_TYPE_CHOOSE_ONE,
		Required:      false,
		IsCryptoType:  true,
		Choices: []string{
			"aes256_hmac",
			"none",
		},
	},
}

// Initialize hands the profile to the framework of the estate.
func Initialize() {
	c2structs.AllC2Data.Get("tcp").AddC2Definition(tcpc2definition)
	c2structs.AllC2Data.Get("tcp").AddParameters(tcpc2parameters)
}
