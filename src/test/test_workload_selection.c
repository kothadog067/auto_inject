#include <dd/workload_selection.h>
#include "test.h"

UTEST(workload_selection, null_entrypoints_dont_crash) {
    workload_selection_init();
    
    // process info
    wls_set_component(NULL);
    wls_set_process_exe(NULL);
    wls_set_process_exe_full_path(NULL);
    wls_set_process_basedir(NULL);
    wls_set_process_cwd(NULL);
    wls_set_process_runtime(NULL);
    
    // language entrypoints
    wls_set_language_entrypoint_file(NULL);
    wls_set_language_entrypoint_jar(NULL);
    wls_set_language_entrypoint_class(NULL);
    wls_set_language_entrypoint_package(NULL);
    wls_set_language_entrypoint_module(NULL);
    wls_set_language_entrypoint_source(NULL);
    
    // runtime info
    wls_set_process_runtime_version(NULL);
    wls_set_process_libc_flavor(NULL);
    wls_set_process_libc_version(NULL);
    
    // system info
    wls_set_machine_architecture(NULL);
    wls_set_hostname(NULL);
    wls_set_os(NULL);
    wls_set_os_distro_name(NULL);
    wls_set_os_distro_codename(NULL);
    wls_set_os_distro_version(NULL);
    wls_set_os_user(NULL);
    wls_set_os_user_group(NULL);
    wls_set_os_kernel_version(NULL);
    wls_set_os_kernel_name(NULL);
    
    wls_set_process_argv(NULL);

    bool result = wls_allow_injection(true);

    ASSERT_TRUE(result);
    
    workload_selection_teardown();
}
