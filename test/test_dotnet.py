import pytest

from .common import (
    parse_docker_base_image,
    oci_package_language,
    DATADOG_INSTALLER_UBUNTU,
    DOTNET_PRINT_ENV_COPY,
    DOTNET_PRINT_ENV_BUILD,
    get_microsoft_registry,
)


def dotnet_build_artifacts(artifacts, sdk):
    libc = "musl" if "alpine" in sdk else "glibc"
    build_artfiacts = "\n".join(
        f"""
        WORKDIR /{artifact["bin"]}-{libc}
        ARG TARGETPLATFORM
        RUN dotnet new console --no-restore --output /{artifact["bin"]}-{libc}
        RUN echo "TARGETPLATFORM: '$TARGETPLATFORM'"
        # On the 3.1 dotnet sdk compalins:
        # error NETSDK1097: It is not supported to publish an application to a single-file without specifying a RuntimeIdentifier. You must either specify a RuntimeIdentifier or set PublishSingleFile to false.
        # The cut,sed recipe is to get the second part of the target platform (linux/<arch>)
        RUN dotnet publish --force -c Release {artifact["extra_params"]} -o ./ -r linux-{libc + "-" if "musl" in libc else ""}`echo $TARGETPLATFORM | cut -d "/" -f 2 | sed 's/amd64/x64/g'`
        """
        for artifact in artifacts
    )
    return f"""
FROM {sdk} AS build-env
{build_artfiacts}
"""


def dotnet_image():
    return f"""
FROM {get_microsoft_registry()}/dotnet/sdk:8.0 AS build-env
WORKDIR /App
RUN dotnet new console --no-restore --output /App

RUN dotnet build /App

{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-dotnet-package", "latest")}
"""


def injector_oci_dotnet_migration():
    return f"""
FROM {get_microsoft_registry()}/dotnet/sdk:8.0 AS build-env
WORKDIR /App
RUN dotnet new console --no-restore --output /App

RUN dotnet build /App

{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-dotnet-package", "latest")}
"""


def oci_profiling_enabled_image(
    tracer_version="latest", runtime_cmds="", customize_app_cmds=""
):
    return f"""
FROM {get_microsoft_registry()}/dotnet/sdk:8.0 AS build-env
WORKDIR /App
RUN dotnet new console
{customize_app_cmds}
RUN dotnet publish -c Release -o /out

FROM dd-inject-print-env AS print-env
{DOTNET_PRINT_ENV_BUILD}
FROM {get_microsoft_registry()}/dotnet/runtime:8.0-jammy
RUN apt-get update && apt-get install -y curl
{DATADOG_INSTALLER_UBUNTU}
{DOTNET_PRINT_ENV_COPY}

RUN datadog-installer install oci://install.datadoghq/apm-inject-package:latest
RUN datadog-installer install oci://install.datadoghq/apm-library-dotnet-package:{tracer_version}

RUN mkdir -p /etc/datadog-agent/inject

# Enable the profiler, which is used as a proxy for whether LD_PRELOAD is set correctly
ENV DD_PROFILING_ENABLED=true
{runtime_cmds}

COPY --from=build-env /out /out
"""


@pytest.mark.parametrize(
    "library_dockerfile", [dotnet_image()], ids=parse_docker_base_image
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_dotnet_injected(
    build_print_env, build_library_image, library_dockerfile, new_injection_mode
):
    logs, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "/App/bin/Debug/net8.0/App && cat /var/log/datadog/dotnet/*",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )

    if new_injection_mode:
        assert "setting envs using new injection mode" in stderr
    else:
        assert "injection configs match!" in stderr

    assert "Datadog.Trace.dll" in logs


@pytest.mark.parametrize(
    "library_dockerfile",
    [oci_profiling_enabled_image("2")],
    ids=parse_docker_base_image,
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_dotnet_ld_preload_not_set_for_old_versions(
    build_print_env,
    build_library_image,
    library_dockerfile,
    platform,
    new_injection_mode,
):
    logs, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "/out/App && cat /var/log/datadog/dotnet/DD-DotNet-Profiler-Native-*",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )

    if new_injection_mode:
        assert "setting envs using new injection mode" in stderr
    else:
        assert "injection configs match!" in stderr

    # Profiler doesn't work on arm64, so have to skip here
    # Asserting the error so that if/when this changes in .NET library, we can change the assertions
    if platform == "arm64":
        assert (
            "Profiler is deactivated because it runs on an unsupported architecture"
            in logs
        )
    else:
        # Enabling profiling will fail unless the LD_PRELOAD value is set,
        # and the wrapper library is loaded correctly. If the log is present,
        # it means the library is not loaded.
        assert (
            "Profiling is disabled: It appears the wrapper library 'Datadog.Linux.ApiWrapper.x64.so' is not correctly loaded"
            in logs
        )
        assert "Initializing the Profiler:" not in logs

        ## Checking that we didn't set LD_PRELOAD at all (as opposed to it just not being loaded correctly)
        assert "LD_PRELOAD current value: <empty>" in logs


@pytest.mark.skip_on_arm64
@pytest.mark.parametrize(
    "library_dockerfile",
    [oci_profiling_enabled_image("3")],
    ids=parse_docker_base_image,
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_dotnet_ld_preload_set_correctly_for_new_versions(
    build_print_env,
    build_library_image,
    library_dockerfile,
    platform,
    new_injection_mode,
):
    logs, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "/out/App && cat /var/log/datadog/dotnet/DD-DotNet-Profiler-Native-*",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )

    if new_injection_mode:
        assert "setting envs using new injection mode" in stderr
    else:
        assert "injection configs match!" in stderr

    # Profiler doesn't work on arm64, so have to skip here
    # Asserting the error so that if/when this changes in .NET library, we can change the assertions
    if platform == "arm64":
        assert (
            "Profiler is deactivated because it runs on an unsupported architecture"
            in logs
        )
    else:
        # If profiling is enabled, we set and loaded ld_preload correctly
        assert "Profiling is disabled: It appears the wrapper library" not in logs
        assert "Initializing the Profiler:" in logs
        assert "LD_PRELOAD current value: <empty>" not in logs


@pytest.mark.parametrize(
    "library_dockerfile",
    [
        oci_profiling_enabled_image(
            "3.9.1-1", runtime_cmds="ENV LD_PRELOAD=/lib/x86_64-linux-gnu/libm.so.6"
        )
    ],
    ids=parse_docker_base_image,
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_dotnet_ld_preload_prepends_values(
    build_print_env, build_library_image, library_dockerfile, new_injection_mode
):
    logs, stderr = build_library_image.run(
        [
            "/usr/local/bin/dotnet-printenv",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )

    if new_injection_mode:
        assert "setting envs using new injection mode" in stderr
    else:
        assert "injection configs match!" in stderr

    # If we prepended to LD_PRELOAD correctly, we should still have the original LD_PRELOAD as a suffix
    assert (
        "LD_PRELOAD=/opt/datadog-packages/datadog-apm-library-dotnet/3.9.1/continuousprofiler/Datadog.Linux.ApiWrapper.x64.so /lib/x86_64-linux-gnu/libm.so.6\n"
        in logs
    )


def dotnet_echo_args():
    return """
    RUN echo 'foreach (var arg in args) { System.Console.WriteLine(arg);}' > Program.cs
    """


@pytest.mark.parametrize(
    "library_dockerfile",
    [oci_profiling_enabled_image("3", customize_app_cmds=dotnet_echo_args())],
    ids=parse_docker_base_image,
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
@pytest.mark.parametrize(
    "test",
    [
        "",
        "Hello World!",
        "arg1 arg2",
        "--arg1 --arg2",
        "-arg1 -arg2",
        "-1 -2 -3 -4 -5 -6 -7 -8 -9 -10 -11 -12 -13 -14 -15 -16 -17 -18 -19 -20 -21 -22 -23 -24 -25 -26 -27 -28 -29 -30 "
        "-31 -32 -33 -34 -35 -36 -37 -38 -39 -40 -41 -42 -43 -44 -45 -46 -47 -48 -49 -50 -51 -52 -53 -54 -55 -56 -57 -58 -59 -60 "
        "-61 -62 -63 -64 -65 -66 -67 -68 -69 -70 -71 -72 -73 -74 -75 -76 -77 -78 -79 -80 -81 -82 -83 -84 -85 -86 -87 -88 -89 -90 "
        "-91 -92 -93 -94 -95 -96 -97 -98 -99 -100 -101 -102 -103 -104 -105 -106 -107 -108 -109 -110 -111 -112 -113 -114 -115 -116 -117 -118 -119 -120 "
        "-121 -122 -123 -124 -125 -126 -127 -128 -129 -130 -131 -132 -133 -134 -135 -136 -137 -138 -139 -140 -141 -142 -143 -144 -145 -146 -147 -148 -149 -150 "
        "-151 -152 -153 -154 -155 -156 -157 -158 -159 -160 -161 -162 -163 -164 -165 -166 -167 -168 -169 -170 -171 -172 -173 -174 -175 -176 -177 -178 -179 -180 "
        "-181 -182 -183 -184 -185 -186 -187 -188 -189 -190 -191 -192 -193 -194 -195 -196 -197 -198 -199 -200 -201 -202 -203 -204 -205 -206 -207 -208 -209 -210 "
        "-211 -212 -213 -214 -215 -216 -217 -218 -219 -220 -221 -222 -223 -224 -225 -226 -227 -228 -229 -230 -231 -232 -233 -234 -235 -236 -237 -238 -239 -240 "
        "-241 -242 -243 -244 -245 -246 -247 -248 -249 -250 -251 -252 -253 -254 -255 -256 -257 -258 -259 -260 -261 -262 -263 -264 -265 -266",
    ],
    ids=[
        "empty",
        "hello world",
        "args",
        "long opts",
        "short opts",
        "many args",
    ],
)
def test_dotnet_execv_includes_arguments(
    build_print_env, build_library_image, library_dockerfile, test, new_injection_mode
):
    logs, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            f"/out/App {test}",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )

    if new_injection_mode:
        assert "setting envs using new injection mode" in stderr
    else:
        assert "injection configs match!" in stderr

    # Should echo the args
    if test == "":
        expected = ""
    else:
        expected = test.replace(" ", "\n") + "\n"
    assert expected == logs


DOTNET_ARTIFACTS = [
    {"bin": "FrameworkDependent", "extra_params": ""},
    {
        "bin": "FrameworkDependentSingleFile",
        "extra_params": "-p:PublishSingleFile=true --self-contained false",
    },
    {
        "bin": "SelfContained",
        "extra_params": "-p:PublishSingleFile=false --self-contained true",
    },
    {
        "bin": "SelfContainedSingleFile",
        "extra_params": "-p:PublishSingleFile=true --self-contained true",
    },
]


@pytest.mark.parametrize(
    "library_dockerfile",
    [
        dotnet_build_artifacts(
            DOTNET_ARTIFACTS, get_microsoft_registry() + "/dotnet/sdk:" + "3.1"
        ),  # no 3.1-alpine
        dotnet_build_artifacts(
            DOTNET_ARTIFACTS, get_microsoft_registry() + "/dotnet/sdk:" + "5.0"
        ),  # no 5.0-alpine
        dotnet_build_artifacts(
            DOTNET_ARTIFACTS, get_microsoft_registry() + "/dotnet/sdk:" + "6.0"
        ),
        dotnet_build_artifacts(
            DOTNET_ARTIFACTS, get_microsoft_registry() + "/dotnet/sdk:" + "6.0-alpine"
        ),
        dotnet_build_artifacts(
            DOTNET_ARTIFACTS, get_microsoft_registry() + "/dotnet/sdk:" + "7.0"
        ),
        dotnet_build_artifacts(
            DOTNET_ARTIFACTS, get_microsoft_registry() + "/dotnet/sdk:" + "7.0-alpine"
        ),
        dotnet_build_artifacts(
            DOTNET_ARTIFACTS, get_microsoft_registry() + "/dotnet/sdk:" + "8.0"
        ),
        dotnet_build_artifacts(
            DOTNET_ARTIFACTS, get_microsoft_registry() + "/dotnet/sdk:" + "8.0-alpine"
        ),
        dotnet_build_artifacts(
            DOTNET_ARTIFACTS, get_microsoft_registry() + "/dotnet/sdk:" + "9.0"
        ),
        dotnet_build_artifacts(
            DOTNET_ARTIFACTS, get_microsoft_registry() + "/dotnet/sdk:" + "9.0-alpine"
        ),
    ],
    ids=parse_docker_base_image,
)
@pytest.mark.parametrize(
    "artifact", DOTNET_ARTIFACTS, ids=[artifact["bin"] for artifact in DOTNET_ARTIFACTS]
)
def test_dotnet_detection(
    build_library_image, library_dockerfile, tmp_path_factory, artifact, request
):
    musl = "alpine" in request.node.name  # get the test name to check if it's alpine
    libc = "musl" if musl else "glibc"
    stdout, stderr = build_library_image.run(
        [
            "sh" if musl else "bash",
            "-c",
            f"cat /etc/os-release ; export LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so; export DD_APM_INSTRUMENTATION_DEBUG=true; /{artifact['bin']}-{libc}/{artifact['bin']}-{libc}; dotnet -version",
        ]
    )

    assert stderr.count("detected language: 'dotnet'") == 2
