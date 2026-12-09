package test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gruntwork-io/go-commons/files"
	"github.com/gruntwork-io/terratest/modules/k8s"
	"github.com/gruntwork-io/terratest/modules/logger"
	"github.com/gruntwork-io/terratest/modules/retry"
	"github.com/gruntwork-io/terratest/modules/shell"
)

// activateGcloudServiceAccount signs gcloud in with the given service account key. It uses a temporary
// CLOUDSDK_CONFIG directory so the runner's (or a developer's) own gcloud configuration is not changed.
// The gcloud and kubectl commands the test runs later inherit that directory.
func activateGcloudServiceAccount(t *testing.T, keyJSON string) {
	if keyJSON == "" {
		return
	}
	configDir := t.TempDir()
	if err := os.Setenv("CLOUDSDK_CONFIG", configDir); err != nil {
		t.Fatalf("could not set CLOUDSDK_CONFIG: %v", err)
	}
	keyFile := filepath.Join(configDir, "key.json")
	if err := os.WriteFile(keyFile, []byte(keyJSON), 0600); err != nil {
		t.Fatalf("could not write the service account key file: %v", err)
	}
	defer os.Remove(keyFile)
	shell.RunCommand(t, shell.Command{
		Command: "gcloud",
		Args:    []string{"auth", "activate-service-account", "--key-file", keyFile, "--quiet"},
	})
}

// kubeWaitUntilNumNodes continuously polls the Kubernetes cluster until there are the expected number of nodes
// registered (regardless of readiness).
func kubeWaitUntilNumNodes(t *testing.T, kubectlOptions *k8s.KubectlOptions, numNodes int, retries int, sleepBetweenRetries time.Duration) {
	statusMsg := fmt.Sprintf("Wait for %d Kube Nodes to be registered.", numNodes)
	message, err := retry.DoWithRetryE(
		t,
		statusMsg,
		retries,
		sleepBetweenRetries,
		func() (string, error) {
			nodes, err := k8s.GetNodesE(t, kubectlOptions)
			if err != nil {
				return "", err
			}

			logger.Log(t, "node count is: ", len(nodes))
			if len(nodes) < numNodes {
				return "", errors.New("Not enough nodes")
			}
			return "Sufficient registered", nil
		},
	)
	if err != nil {
		logger.Logf(t, "Error waiting for expected number of nodes: %s", err)
		t.Fatal(err)
	}
	logger.Logf(t, "%s", message)
}

// Verify that all the nodes in the cluster reach the Ready state.
func verifyGkeNodesAreReady(t *testing.T, kubectlOptions *k8s.KubectlOptions) {
	kubeWaitUntilNumNodes(t, kubectlOptions, 3, 90, 10*time.Second)

	// TODO: Is this line really necessary?
	// k8s.WaitUntilAllNodesReady(t, kubectlOptions, 90, 10*time.Second)

	readyNodes := k8s.GetReadyNodes(t, kubectlOptions)
	logger.Log(t, "k8s.GetReadyNodes returned: ", len(readyNodes), " nodes.")
}

func copyFileWithNewName(t *testing.T, src string, dest string) {
	if copyErr := files.CopyFile(src, dest); copyErr != nil {
		fmt.Println("😩 calling t.FailNow(): failed copying from: ", src, " to: ", dest, " with error: ", copyErr)
		t.FailNow()
	} else {
		fmt.Println("✌️ Success! Copied from: ", src, " to: ", dest)
	}
}

func copyFiles(t *testing.T, filesToCopy []string, source string, destination string) {
	for _, file := range filesToCopy {
		src := source + "/" + file
		dest := destination + "/" + file
		copyErr := files.CopyFile(src, dest)
		if copyErr != nil {
			fmt.Println("😩 calling t.FailNow(): failed copying from: ", src, " to: ", dest, " with error: ", copyErr)
			t.FailNow()
		} else {
			fmt.Println("✌️ Success! Copied from: ", src, " to: ", dest)
		}
	}
}
