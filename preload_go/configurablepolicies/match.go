package configurablepolicies

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"unsafe"

	"github.com/richardartoul/molecule"
	"github.com/richardartoul/molecule/src/codec"

	"github.com/datadog/preload_go/configurablepolicies/pb"
)

// TODO: add protoc to toolchain builds
// \go:generate protoc --proto_path=./ --go_opt=Mpolicies.proto=./pb --go_out=./ ./policies.proto

const MaxPoliciesSize int64 = 2 * 1024 * 1024

type Decision int

const (
	Default Decision = iota
	Allow
	Deny
)

type ProcessProperties struct {
	Exe  string
	Args []string
}

type ProtobufPolicies struct {
	bytes []byte
}

func ReadPolicies() (ProtobufPolicies, error) {
	f, err := os.Open(CompiledPoliciesPath)
	if os.IsNotExist(err) {
		return ProtobufPolicies{}, nil
	} else if err != nil {
		return ProtobufPolicies{}, err
	}
	defer f.Close()

	reader := io.LimitedReader{
		R: f,
		N: MaxPoliciesSize,
	}
	bytes, err := io.ReadAll(&reader)
	if err != nil {
		return ProtobufPolicies{}, err
	}
	if int64(len(bytes)) == MaxPoliciesSize {
		return ProtobufPolicies{}, fmt.Errorf("policies file is too big")
	}
	return ProtobufPolicies{bytes: bytes}, nil
}

// MatchPolicies implements a zero copy/zero allocation matching of configurable deny or allow policies
func MatchPolicies(policies ProtobufPolicies, properties *ProcessProperties) (Decision, error) {
	if len(policies.bytes) == 0 {
		return Default, nil
	}
	buf := codec.Buffer{}
	buf.Reset(policies.bytes)

	version := pb.Version_UnknownVersion
	v1Policies := []byte{}

	// Decode Policies message
	const VersionFieldNum = 1
	const PoliciesFieldNum = 2
	err := molecule.MessageEach(&buf, func(fieldNum int32, value molecule.Value) (shouldContinue bool, err error) {
		switch fieldNum {
		case VersionFieldNum:
			versionValue, err := value.AsInt32()
			if err != nil {
				return false, err
			}
			version = pb.Version(versionValue)
		case PoliciesFieldNum:
			v1Policies, err = value.AsBytesUnsafe()
			if err != nil {
				return false, err
			}
		}
		return true, nil
	})
	if err != nil {
		return Deny, err
	}
	if version != pb.Version_VersionV1 {
		return Deny, fmt.Errorf("unrecognized policies version")
	}

	return MatchPoliciesV1(v1Policies, properties)
}

func MatchPoliciesV1(policies []byte, properties *ProcessProperties) (Decision, error) {
	allow := []byte{}
	deny := []byte{}
	instrumentDefaultSupportedProcesses := false
	buf := codec.Buffer{}
	buf.Reset(policies)

	// Decode PoliciesV1 message
	const InstrumentDefaultSupportedProcessesFieldNum = 1
	const AllowFieldNum = 2
	const DenyFieldNum = 3
	err := molecule.MessageEach(&buf, func(fieldNum int32, value molecule.Value) (shouldContinue bool, err error) {
		switch fieldNum {
		case InstrumentDefaultSupportedProcessesFieldNum:
			instrumentDefaultSupportedProcesses, err = value.AsBool()
			if err != nil {
				return false, err
			}
		case AllowFieldNum:
			allow, err = value.AsBytesUnsafe()
			if err != nil {
				return false, err
			}
		case DenyFieldNum:
			deny, err = value.AsBytesUnsafe()
			if err != nil {
				return false, err
			}
		}
		return true, nil
	})
	if err != nil {
		return Default, err
	}

	matchAllow, err := matchProcessMatcherList(allow, properties)
	if err != nil {
		return Default, err
	}
	if matchAllow {
		return Allow, nil
	}
	if instrumentDefaultSupportedProcesses {
		matchDeny, err := matchProcessMatcherList(deny, properties)
		if err != nil {
			return Default, err
		}
		if matchDeny {
			return Deny, nil
		}
	} else {
		return Deny, nil
	}
	return Default, nil
}

func matchProcessMatcherList(list []byte, properties *ProcessProperties) (bool, error) {
	if len(list) == 0 {
		return false, nil
	}
	buf := codec.Buffer{}
	buf.Reset(list)
	var matches bool

	// Decode ProcessMatcherList message
	const ProcessMatcherFieldNum = 1 // repeated field
	err := molecule.MessageEach(&buf, func(fieldNum int32, value molecule.Value) (shouldContinue bool, err error) {
		if fieldNum != ProcessMatcherFieldNum {
			return false, fmt.Errorf("unrecognized field num in list")
		}
		entry, err := value.AsBytesUnsafe()
		if err != nil {
			return false, err
		}
		matches, err = matchProcess(entry, properties)
		if err != nil {
			return false, err
		}
		return !matches, nil
	})
	if err != nil {
		return false, err
	}
	return matches, nil
}

type PropertyType int

const (
	UnknownPropertyType PropertyType = iota
	Command
	Executable
)

func matchProcess(processMatcherBytes []byte, properties *ProcessProperties) (matches bool, err error) {
	var (
		match                = pb.Match_MatchUnknown
		propertyMatcherBytes []byte
		propertyType         PropertyType = UnknownPropertyType
	)
	buf := codec.Buffer{}
	buf.Reset(processMatcherBytes)

	// Decode ProcessMatcher message
	const PropertyFieldNum = 1
	const MatchFieldNum = 2
	err = molecule.MessageEach(&buf, func(fieldNum int32, pbValue molecule.Value) (shouldContinue bool, err error) {
		switch fieldNum {
		case PropertyFieldNum:
			propertyUnion, err := pbValue.AsBytesUnsafe()
			if err != nil {
				return false, err
			}
			propertyType, propertyMatcherBytes, err = deserializeProperty(propertyUnion)
			if err != nil {
				return false, err
			}
		case MatchFieldNum:
			matchPb, err := pbValue.AsInt32()
			if err != nil {
				return false, err
			}
			match = pb.Match(matchPb)
		}
		return true, nil
	})
	if err != nil {
		return false, err
	}

	switch propertyType {
	case Command:
		return matchBytesList(properties.Args, propertyMatcherBytes, match)
	case Executable:
		return matchBytes(properties.Exe, propertyMatcherBytes, match), nil
	}
	return false, nil
}

func matchBytesList(propertyValues []string, propertyMatcherBytes []byte, match pb.Match) (bool, error) {
	buf := codec.Buffer{}
	buf.Reset(propertyMatcherBytes)

	value := molecule.Value{}

	var i int
	var propertyValue string

	// Decode BytesList message and perform matching at the same time
	const EntryFieldNum = 1
	for i, propertyValue = range propertyValues {
		propertyValueBytes := unsafe.Slice(unsafe.StringData(propertyValue), len(propertyValue))
		fieldNum, err := molecule.Next(&buf, &value)
		if err != nil {
			return false, err
		}
		if fieldNum != EntryFieldNum {
			return false, fmt.Errorf("unrecognized field in match bytes list")
		}
		propertyMatcherBytes, err := value.AsBytesUnsafe()
		if err != nil {
			return false, err
		}
		if buf.EOF() {
			// this is the last entry in the matcher list
			switch match {
			case pb.Match_Exact:
				if i != len(propertyValues)-1 {
					// we match exactly, and this is no the last entry in the values list
					return false, nil
				}
				return bytes.Equal(propertyValueBytes, propertyMatcherBytes), nil
			case pb.Match_Prefix:
				return bytes.HasPrefix(propertyValueBytes, propertyMatcherBytes), nil
			}
		}
		if !bytes.Equal(propertyValueBytes, propertyMatcherBytes) {
			return false, nil
		}
	}
	return false, nil
}

func matchBytes(propertyValue string, propertyMatcherBytes []byte, match pb.Match) bool {
	propertyValueBytes := unsafe.Slice(unsafe.StringData(propertyValue), len(propertyValue))
	switch match {
	case pb.Match_Exact:
		return bytes.Equal(propertyValueBytes, propertyMatcherBytes)
	case pb.Match_Prefix:
		return bytes.HasPrefix(propertyValueBytes, propertyMatcherBytes)
	}
	return false
}

func deserializeProperty(propertyUnionBytes []byte) (ty PropertyType, propertyBytes []byte, err error) {
	buf := codec.Buffer{}
	buf.Reset(propertyUnionBytes)

	value := molecule.Value{}

	// Decode Property oneof message
	const ExecutableFieldNum = 1
	const CommandLineFieldNum = 2
	fieldNum, err := molecule.Next(&buf, &value)
	if err != nil {
		return UnknownPropertyType, nil, err
	}
	propertyBytes, err = value.AsBytesUnsafe()
	if err != nil {
		return UnknownPropertyType, nil, err
	}
	switch fieldNum {
	case ExecutableFieldNum:
		return Executable, propertyBytes, nil
	case CommandLineFieldNum:
		return Command, propertyBytes, nil
	}
	return UnknownPropertyType, nil, nil
}
