import dataclasses
import os
import platform
import shutil
import subprocess
import json
from typing import Dict
from typing import List
from typing import Literal
from typing import Optional
from typing import Tuple
from typing import Union


def get_platform() -> Union[Literal["amd64"], Literal["arm64"]]:
    p = platform.platform()
    if "x86_64" in p:
        return "amd64"
    if "aarch64" in p or "arm64" in p:
        return "arm64"
    raise Exception(f"Unsupported architecture for '{p}'")


def docker_platform():
    a = get_platform()
    if a == "amd64":
        return "linux/amd64"
    return "linux/arm64/v8"


@dataclasses.dataclass
class DockerBuildError(Exception):
    image: str
    stdout: Optional[str]
    stderr: Optional[str]

    def __str__(self):
        return f"Error building image '{self.image}': {self.stderr}"


def docker_build(
    tag,
    dockerfile,
    context,
    platform=None,
    default_volumes=None,
    default_network=None,
    default_detach=None,
    stdout=subprocess.PIPE,
    stderr=subprocess.PIPE,
):
    if platform is None:
        platform = docker_platform()

    # For pytest-xdist parallel execution, append worker ID to image tag
    # to avoid concurrent build conflicts with Docker 27.3.1+
    worker_id = os.environ.get("PYTEST_XDIST_WORKER", "")
    if worker_id:
        unique_tag = f"{tag}-{worker_id}"
    else:
        unique_tag = tag

    cmd = [
        shutil.which("docker"),
        "buildx",
        "build",
        f"--platform={platform}",
        "--provenance=false",
        "--sbom=false",
        "--output=type=docker",
        f"--tag={unique_tag}",
        f"--file={dockerfile}",
        context,
    ]
    p = subprocess.run(cmd, stdout=stdout, stderr=stderr)
    if p.returncode != 0:
        raise DockerBuildError(
            image=unique_tag,
            stdout=p.stdout.decode(errors="replace") if p.stdout else None,
            stderr=p.stderr.decode(errors="replace") if p.stderr else None,
        )

    # If we added worker ID suffix, also tag the image without suffix
    # This allows COPY --from=image to work in Dockerfiles
    if worker_id:
        result = subprocess.run(
            [shutil.which("docker"), "tag", unique_tag, tag],
            capture_output=True,
            text=True,
        )
        if result.returncode != 0:
            raise DockerBuildError(
                image=tag,
                stdout=result.stdout,
                stderr=f"Failed to tag {unique_tag} as {tag}: {result.stderr}",
            )

    return DockerImage(
        image=unique_tag,
        default_volumes=default_volumes,
        default_network=default_network,
        default_detach=default_detach,
    )


class DockerContainer:
    def __init__(self, container_id, network):
        self.container_id = container_id
        self.network = network

    def kill(self):
        subprocess.run(
            [shutil.which("docker"), "kill", self.container_id], check=True, timeout=10
        )

    def wait(self, timeout=None):
        subprocess.run(
            [shutil.which("docker"), "wait", self.container_id],
            check=True,
            timeout=timeout,
        )

    def remove(self, force=False):
        subprocess.run([shutil.which("docker"), "kill", self.container_id], check=True)

    def is_running(self):
        try:
            result = subprocess.run(
                ["docker", "inspect", "-f", "{{.State.Running}}", self.container_id],
                stdout=subprocess.PIPE,
                stderr=subprocess.PIPE,
                text=True,
                check=True,
            )
            return result.stdout.strip() == "true"
        except subprocess.CalledProcessError as e:
            print(f"Error checking container status: {e.stderr}")
            return False

    def ip(self):
        try:
            result = subprocess.run(
                ["docker", "inspect", self.container_id],
                capture_output=True,
                text=True,
                check=True,
            )
            data = json.loads(result.stdout)
            ip_address = data[0]["NetworkSettings"]["Networks"][self.network][
                "IPAddress"
            ]
            return ip_address.strip()
        except subprocess.CalledProcessError as e:
            print(f"Error checking container IP: {e.stderr}")
            return False

    def logs(self, stdout=True, stderr=False) -> str:
        assert stdout ^ stderr
        p = subprocess.run(
            [shutil.which("docker"), "logs", self.container_id],
            capture_output=True,
            check=True,
            text=True,
        )
        if stdout:
            return p.stdout
        return p.stderr


def docker_run(
    image: str,
    environment: Union[Dict[str, str], List[str]],
    volumes: List[str],
    ports: Dict[str, str],
    network: str,
    detach: bool,
    platform: Optional[bool] = None,
    command: Optional[List[str]] = None,
) -> Union[Tuple[bytes, bytes], DockerContainer]:
    if platform is None:
        platform = docker_platform()
    cmd = [
        shutil.which("docker"),
        "run",
        "--rm",
        f"--platform={platform}",
    ]
    if network:
        cmd.extend(["--network", f"{network}"])
    if detach:
        cmd.append("--detach")
    for volume in volumes:
        cmd.extend(["--volume", f"{volume}"])
    for host, container in ports.items():
        cmd.extend(["--publish", f"{host}:{container}"])
    if isinstance(environment, list):
        for env in environment:
            cmd.extend(["--env", env])
    else:
        for key, value in environment.items():
            cmd.extend(["--env", f"{key}={value}"])
    cmd.append(image)
    if command:
        cmd.extend(command)

    print(cmd)

    p = subprocess.run(
        cmd,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        # text=True
    )
    if detach:
        return DockerContainer(container_id=p.stdout.decode().strip(), network=network)
    return p.stdout, p.stderr


@dataclasses.dataclass
class DockerImage:
    image: str
    default_detach: bool
    default_network: str = ""
    default_volumes: List[str] = dataclasses.field(default_factory=list)

    def run(
        self,
        cmd: List[str] = [],
        env: Dict[str, str] = {},
        volumes: Optional[List[str]] = None,
        ports: Dict[str, str] = {},
        network: Optional[str] = None,
        detach: Optional[bool] = None,
        platform: Optional[str] = "",
    ):
        if network is None:
            network = self.default_network
        if volumes is None:
            volumes = self.default_volumes
        if detach is None:
            detach = self.default_detach
        if platform is None:
            platform = docker_platform()
        return docker_run(
            image=self.image,
            command=cmd,
            environment=env,
            volumes=volumes,
            platform=platform,
            ports=ports,
            network=network,
            detach=detach,
        )
