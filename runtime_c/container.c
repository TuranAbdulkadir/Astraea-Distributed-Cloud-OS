#define _GNU_SOURCE
#include "container.h"
#include <stdio.h>
#include <stdlib.h>
#include <sched.h>
#include <sys/wait.h>
#include <sys/mount.h>
#include <unistd.h>
#include <string.h>

// Stack size for the cloned process (1MB)
#define STACK_SIZE (1024 * 1024)

// The function that runs inside the isolated namespace
static int child_process(void* arg) {
    ContainerConfig* config = (ContainerConfig*)arg;

    printf("[Container-C] Isolated process started (PID: %d)\n", getpid());

    // 1. Set Hostname (UTS Namespace)
    if (sethostname(config->hostname, strlen(config->hostname)) != 0) {
        perror("sethostname failed");
        return -1;
    }

    // 2. Chroot into the root filesystem (MNT Namespace)
    // In a real system, we would also mount /proc, /sys, etc.
    // For this simulation, we'll just print what we *would* do.
    printf("[Container-C] Changing root filesystem to: %s\n", config->rootfs_path);
    /* 
    if (chroot(config->rootfs_path) != 0) {
        perror("chroot failed");
        return -1;
    }
    if (chdir("/") != 0) {
        perror("chdir failed");
        return -1;
    }
    */

    // 3. Execute the command
    printf("[Container-C] Executing command: %s\n", config->command);
    
    // Split command for execvp (simplified)
    char* args[] = {config->command, NULL};
    
    // We simulate execution here so the demo can run on any system without a real rootfs
    printf("[Container-C] --- SIMULATED EXECUTION --- \n");
    printf("              Hello from inside the isolated container!\n");
    printf("              Hostname is now: %s\n", config->hostname);
    printf("[Container-C] --- END SIMULATION --- \n");

    return 0;
}

int launch_isolated_container(ContainerConfig* config) {
    printf("[Runtime-C] Launching container with Hostname: %s\n", config->hostname);

    // Allocate stack for the child process
    char* stack = malloc(STACK_SIZE);
    if (!stack) {
        perror("Failed to allocate stack");
        return -1;
    }
    char* stack_top = stack + STACK_SIZE;

    // Flags for clone() syscall to create new namespaces
    // CLONE_NEWUTS: Hostname isolation
    // CLONE_NEWPID: PID isolation
    // CLONE_NEWNS:  Mount isolation (rootfs)
    // CLONE_NEWNET: Network isolation
    int clone_flags = SIGCHLD;
    
    // Add namespace flags if supported by OS (this requires root privileges on Linux)
    #ifdef CLONE_NEWUTS
    clone_flags |= CLONE_NEWUTS | CLONE_NEWPID | CLONE_NEWNS;
    #endif

    // Clone the process
    pid_t child_pid = clone(child_process, stack_top, clone_flags, config);
    
    if (child_pid == -1) {
        perror("clone failed (Are you running as root on Linux?)");
        free(stack);
        return -1;
    }

    printf("[Runtime-C] Container process created with PID: %d\n", child_pid);

    // Wait for the container to exit
    int status;
    waitpid(child_pid, &status, 0);
    
    printf("[Runtime-C] Container process %d exited with status %d\n", child_pid, WEXITSTATUS(status));

    free(stack);
    return child_pid;
}
