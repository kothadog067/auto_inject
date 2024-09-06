import dataclasses
import platform
import shutil
import subprocess
from typing import Dict
from typing import List
from typing import Literal
from typing import Optional
from typing import Union

import docker


docker_client = docker.from_env()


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
    cmd = [
        shutil.which("docker"),
        "build",
        f"--platform={platform}",
        "--progress=plain",
        f"--tag={tag}",
        f"--file={dockerfile}",
        context,
    ]
    p = subprocess.run(cmd, stdout=stdout, stderr=stderr)
    if p.returncode != 0:
        raise DockerBuildError(
            image=tag,
            stdout=p.stdout.decode(errors="replace") if p.stdout else None,
            stderr=p.stderr.decode(errors="replace") if p.stderr else None,
        )
    return DockerImage(
        image=tag,
        default_volumes=default_volumes,
        default_network=default_network,
        default_detach=default_detach,
    )


docker_run = docker_client.containers.run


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
        ports: List[Dict[str, str]] = [],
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
            stderr=True,
        )
