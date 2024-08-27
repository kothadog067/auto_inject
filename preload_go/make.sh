set_install_path() {
	if [ -z "${INSTALL_PATH}" ]; then
        if [ -z "${INJECT_VERSION}" ]; then
            return 1
        else
            export INSTALL_PATH="/opt/datadog-packages/datadog-apm-inject/${INJECT_VERSION}"
        fi
	fi
    return 0
}

set_go_build_options() {
    if [ -z "${GO_BUILD_OPTIONS}" ]; then
        if ! set_install_path; then 
            echo "GO_BUILD_OPTIONS, INSTALL_PATH and INJECT_VERSION are not set, set at least one"
            return 1
        fi
		export GO_BUILD_OPTIONS="-ldflags=\"-X 'github.com/datadog/preload_go.BaseApmPath=$INSTALL_PATH' -X 'github.com/datadog/preload_go.InjectorVersion=${INJECT_VERSION:-unknown}'\""
    fi
}

build_go() {
    if ! set_go_build_options; then
        return 1
    fi
    # As GO_BUILD_OPTIONS contains \" chars we need to use eval
	eval CGO_ENABLED=0 go build $GO_BUILD_OPTIONS ./cmd/process
	eval CGO_ENABLED=0 go build $GO_BUILD_OPTIONS ./cmd/auto_inject_runc
}

set_c_build_options() {
    if [ -z "${C_BUILD_OPTIONS}" ]; then
        if ! set_install_path; then 
            echo "C_BUILD_OPTIONS, INSTALL_PATH and INJECT_VERSION are not set, set at least one"
            return 1
        fi
		export C_BUILD_OPTIONS="-DLAUNCHER_PRELOAD_PATH=\"${INSTALL_PATH}/inject/glibc-launcher.preload.so\" -DMUSL_LAUNCHER_PRELOAD_PATH=\"${INSTALL_PATH}/inject/musl-launcher.preload.so\""
	fi 
}

build_c() {
    if ! set_c_build_options; then
        return 1
    fi
	gcc -std=c99 -shared -fPIC -o ./launcher.preload.so ../librouter.c -fvisibility=hidden ${C_BUILD_OPTIONS} \
    -Werror -Wall -Wextra -funsigned-char -fwrapv -fno-stack-protector -Wconversion \
    -Wno-sign-conversion -Wmissing-format-attribute \
    -Wpointer-arith -Wformat-nonliteral -Winit-self \
    -Wwrite-strings -Wshadow -Wenum-compare -Wempty-body \
    -Wparentheses -Wcast-align -Wstrict-aliasing \
    --pedantic-errors -Wno-implicit-function-declaration -Wno-missing-braces -Wno-missing-field-initializers
}

set_rust_build_options() {
    if ! set_install_path; then 
        echo "INSTALL_PATH and INJECT_VERSION are not set, set at least one"
        return 1
    fi
}

build_rust() {
    if ! set_rust_build_options; then
        return 1
    fi
    cargo build --release --manifest-path=../Cargo.toml
}

"$@"
