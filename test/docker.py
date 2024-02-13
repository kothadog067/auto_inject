import dataclasses
import platform
import shutil
import subprocess
from typing import Dict
from typing import List
from typing import Optional

import docker


docker_client = docker.from_env()


def arch():
    p = platform.platform()
    if "x86_64" in p:
        return "amd64"
    if "aarch64" in p or "arm64" in p:
        return "arm64"
    raise Exception(f"Unsupported architecture for '{p}'")


def docker_arch():
    a = arch()
    if a == "amd64":
        return "linux/amd64"
    return "linux/arm64/v8"


def docker_build(
    tag,
    dockerfile,
    context,
    default_volumes=None,
    default_network=None,
    default_detach=None,
):
    cmd = [
        shutil.which("docker"),
        "build",
        f"--platform={docker_arch()}",
        "--progress=plain",
        f"--tag={tag}",
        f"--file={dockerfile}",
        context,
    ]
    subprocess.run(cmd, check=True)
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
    ):
        if network is None:
            network = self.default_network
        if volumes is None:
            volumes = self.default_volumes
        if detach is None:
            detach = self.default_detach
        return docker_run(
            image=self.image,
            command=cmd,
            environment=env,
            volumes=volumes,
            ports=ports,
            network=network,
            detach=detach,
            stderr=True,
        )
