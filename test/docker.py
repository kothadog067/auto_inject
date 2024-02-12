import dataclasses
import platform
import shutil
import subprocess
from typing import Dict
from typing import List
from typing import Optional
from typing import Tuple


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


def docker_build(tag, dockerfile, context, default_network=None):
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
        default_network=default_network,
    )


def docker_run(
    image: str,
    name: str,
    cmd: List[str],
    env: Dict[str, str],
    volumes: List[Tuple[str, str]],
    ports: List[Tuple[str, str]],
    network: str,
):
    docker = shutil.which("docker")
    _cmd: List[str] = [
        docker,
        "run",
        "-i",
        "--rm",
        "--name=%s" % name,
        "--network=%s" % network,
    ]
    for k, v in env.items():
        _cmd.extend(["-e", "%s=%s" % (k, v)])
    for k, v in volumes:
        _cmd.extend(["-v", "%s:%s" % (k, v)])
    for k, v in ports:
        _cmd.extend(["-p", "%s:%s" % (k, v)])
    _cmd += [image]
    _cmd.extend(cmd)

    # Run the docker container
    r = subprocess.run(_cmd, capture_output=True)
    return r


@dataclasses.dataclass
class DockerImage:
    image: str
    default_network: str = ""

    def run(
        self,
        cmd: List[str],
        env: Dict[str, str] = {},
        volumes: List[Tuple[str, str]] = [],
        ports: List[Tuple[str, str]] = [],
        network: Optional[str] = None,
    ):
        if network is None:
            network = self.default_network
        return docker_run(self.image, "test", cmd, env, volumes, ports, network)
