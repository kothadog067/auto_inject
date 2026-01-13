package injector_e2e_tests

import (
  "testing"
  "flag"

  "github.com/DataDog/datadog-agent/test/new-e2e/pkg/e2e"
  "github.com/DataDog/datadog-agent/test/new-e2e/pkg/environments"
)

// Find a way to select the backend. Could be:
//  - docker (local dev).
//  - EC2 instances.

var injector_dll = flag.String("dll", "", "Path of the injector DLL");

type vmSuite struct {
  e2e.BaseSuite[environments.VM]
}

func TestVMSuite(t *testing.T) {
  if *injector_dll == "" {
    t.Fatal("missing path to injector dll");
  }

  suiteParams := []e2e.SuiteOption{e2e.WithProvisioner(awshost.ProvisionerNoAgentNoFakeIntake(awshost.WithRunOptions(ec2.WithEC2InstanceOptions(ec2.WithOS(os.WindowsServerDefault)))))}
	e2e.Run(t, &vmSuite{}, suiteParams)
}

func (suite *vmSuite) TestIIS() {
  vm := v.Env().RemoteHost

	// successful command should return the output
	out, err := vm.Execute("echo hello")
	v.Assert().NoError(err)
	v.Assert().Contains(out, "hello")

	// invalid commands should return an error
	_, err = vm.Execute("not-a-command")
	v.Assert().Error(err, "invalid command should return an error")

	// specific exit code should be returned
	_, err = vm.Execute("exit 2")
	v.Assert().Error(err, "non-zero exit code should return an error")
	assertExitCodeEqual(v.T(), err, 2, "specific exit code should be returned")
}

