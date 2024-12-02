/**
 * This small program is used to replace the real inject/process binary and
 * output whatever we want.
 *  It reads _DD_FAKE_INJECTOR_OUTPUT_FILE and writes the content of the file to
 * stdout.
 *
 * It's written in C so we can statically link it and replace inject/process without
 * risking cyclic injection.
 */

#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>
#include <fcntl.h>
#include <errno.h>

int main()
{
    char *output_file = getenv("_DD_FAKE_INJECTOR_OUTPUT_FILE");
    if (output_file == NULL)
    {
        exit(1);
    }
    int output_file_fd = open(output_file, O_RDONLY);
    char buf[1024] = {0};
    while (1)
    {
        ssize_t bytes_read = read(output_file_fd, buf, sizeof(buf));
        if (errno != 0)
        {
            perror("Error reading outputfile");
        }
        if (bytes_read <= 0)
        {
            break;
        }

        ssize_t bytes_written = write(STDOUT_FILENO, buf, bytes_read);
        if (errno != 0)
        {
            perror("Error writing output to stdout");
        }

        if (bytes_written < bytes_read)
        {
            break;
        };
    };

    return 0;
}