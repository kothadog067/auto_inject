// need to add copyright header!
#define _GNU_SOURCE

#include <stdio.h>
#include <stdlib.h>
#include <assert.h>
#include <string.h>


#include <Python.h>

#include <dd/languages.h>

#include "dd-inject-python.h"

typedef struct py_ctx {
    PyObject* main_module;
    PyObject* globalDict;
    PyGILState_STATE gstate;
} py_ctx_t;

py_ctx_t py_ctx = {0};

/*
----------------------------------
1  |  1-8   PY_MAJOR_VERSION  0x03
----------------------------------
2  |  9-16  PY_MINOR_VERSION  0x04
----------------------------------
3  |  17-24 PY_MICRO_VERSION  0x01
----------------------------------
   |  25-28 PY_RELEASE_LEVEL  0xA
4  |
   |  29-32 PY_RELEASE_SERIAL 0x2
----------------------------------
Thus 3.4.1a2 is hexversion 0x030401a2 and 3.10.0 is hexversion 0x030a00f0.
*/
// Part of the Stable ABI since version 3.11.
EXTERN_WEAK const unsigned long Py_Version;
#define MAJOR_POS 3*8
#define MINOR_POS 2*8
#define PATCH_POS 1*8

#define PYTHON_MAX_VERSION_LENGTH 20

// Stable API
// "3.0a5+ (py3k:63103M, May 12 2008, 00:53:55) \n[GCC 4.2.3]"
EXTERN_WEAK const char *Py_GetVersion(void);

/**
 * @brief Try to exploit the linker\loader to find a symbol that is
 * 'unique[ish]' to python
 */
int python_match(void) {
  return (&Py_Version || Py_GetVersion) ? 1 : 0;
}

static inline int Py_Version_to_semver_t(semver_t *python_version_out) {
  if (!python_match()) {
    return 0;
  }
  python_version_out->major = (Py_Version >> MAJOR_POS) & 0xff;
  python_version_out->minor = (Py_Version >> MINOR_POS) & 0xff;
  python_version_out->patch = (Py_Version >> PATCH_POS) & 0xff;
  return 1;
}

static inline int Py_GetVersion_to_semver_t(semver_t *python_version_out) {
  if (!python_match()) {
    return 0;
  }
  char *python_version_ptr = strdup(Py_GetVersion());

  int res = parse_semver_string(python_version_ptr, python_version_out);
  free(python_version_ptr);
  return res;
}

int python_get_version(semver_t *python_version_out) {
  if (&Py_Version) {
    return Py_Version_to_semver_t(python_version_out);
  }

  if (Py_GetVersion) {
    return Py_GetVersion_to_semver_t(python_version_out);
  }

  return 0;
}

int python_get_version_string(char* out, size_t out_max_len) {
  semver_t python_version;

  if (out_max_len < 1 || !out || !python_get_version(&python_version)) {
    return 0;
  }

  return semver_to_string(out, out_max_len, &python_version);
}

int python_inject_preload(void) {
    // do nothing
    return 1;
}

int python_inject_running(void) {
    printf("->inject_python(void *arg)!\n");
    while (Py_IsInitialized()==0 ) {
        printf("Sleeping!\n");
        sleep(5);
    }


    printf("Py_IsInitialized()!\n");

    // TODO: overwrite from envar
    // sudo ln -s $(pwd)/src/lang-python/inject.py /opt/datadog-packages/datadog-apm-library-python/stable/inject.py
    const char *file = "/opt/datadog-packages/datadog-apm-library-python/stable/inject.py";
    int return_code = 1;
    printf("inject_python_file!\n");

    // register our thread and aquire the GIL
    py_ctx.gstate = PyGILState_Ensure();
    printf("<-PyGILState_Ensure();\n");

    py_ctx.main_module = PyImport_AddModule("__main__");
    if (py_ctx.main_module == NULL) {
        return_code = 0;
    }
    py_ctx.globalDict = PyModule_GetDict(py_ctx.main_module);  // borrowed ref


    FILE *fp = fopen(file, "r");
    if (fp == NULL) {
        perror("Error opening file");
        goto cleanup;
        return_code = 0;
    }

    PyObject *local_dict = PyThreadState_GetDict();

    PyObject *res = PyRun_File(fp, file, Py_file_input, py_ctx.globalDict, local_dict);

    if (res == NULL) {
        PyErr_Print();
    }

cleanup:
    Py_DECREF(res);
    printf("decresed ref for res\n");
    Py_DECREF(py_ctx.main_module);
    printf("decresed ref for main_module\n");
    PyGILState_Release(py_ctx.gstate);
    printf("released gstate\n");
    fclose(fp);
    printf("done!\n");

    return return_code;
    return 1;
}

int python_inject(void) {
    if (is_injected_during_runtime()) {
        return python_inject_running();
    } else {
        return python_inject_preload();
    }
}

language_operations const python_operations = {
  .codename = "python",
  .get_version_semver = python_get_version,
  .get_version_string = python_get_version_string,
  .inject = python_inject,
  .is_match = python_match
};
