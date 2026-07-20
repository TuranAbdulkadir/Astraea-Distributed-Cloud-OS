#ifndef CONTAINER_H
#define CONTAINER_H

#include <stdbool.h>

// Configuration for a container
typedef struct {
    char* hostname;
    char* rootfs_path;
    char* command;
} ContainerConfig;

// Core C function to launch a process in isolated namespaces
// Returns the PID of the isolated process, or -1 on error.
int launch_isolated_container(ContainerConfig* config);

#endif // CONTAINER_H
