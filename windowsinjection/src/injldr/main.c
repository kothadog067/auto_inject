#define _ARM_WINAPI_PARTITION_DESKTOP_SDK_AVAILABLE 1

#include <stdio.h>
#include <windows.h>

#include "install.h"

BOOLEAN
DoInstallUninstall(_In_ BOOLEAN Install) {
  TCHAR driverLocation[MAX_PATH] = {0};

  //
  // The driver is not started yet so let us install the driver.
  // First setup full path to driver name.
  //

  if (!SetupDriverName(driverLocation, sizeof(driverLocation))) {
    return FALSE;
  }

  if (Install) {
    if (!ManageDriver(TEXT(DRIVER_NAME), driverLocation, DRIVER_FUNC_INSTALL)) {
      printf("Unable to install driver.\n");

      //
      // Error - remove driver.
      //

      ManageDriver(TEXT(DRIVER_NAME), driverLocation, DRIVER_FUNC_REMOVE);

      return FALSE;
    }
  } else {
    //
    // Ignore errors.
    //

    ManageDriver(TEXT(DRIVER_NAME), driverLocation, DRIVER_FUNC_REMOVE);
  }

  return TRUE;
}

int main(int argc, char *argv[]) {
  //
  // Parse command-line parameters.
  //

  if (argc == 2) {
    TCHAR DriverLocation[MAX_PATH];
    SetupDriverName(DriverLocation, sizeof(DriverLocation));

    if (!strcmp(argv[1], "-i")) {
      printf("Installing driver...\n");

      if (DoInstallUninstall(TRUE)) {
        printf("Driver installed!\n");
      } else {
        printf("Error!\n");
        return EXIT_FAILURE;
      }
    } else if (!strcmp(argv[1], "-u")) {
      printf("Uninstalling driver...\n");

      DoInstallUninstall(FALSE);

      return EXIT_SUCCESS;
    }
  } else {
    printf("Error, no command provided. Should be called with -i or -u\n");
    return EXIT_FAILURE;
  }
}
