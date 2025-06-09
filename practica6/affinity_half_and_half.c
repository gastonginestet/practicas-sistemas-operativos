#define _GNU_SOURCE // For sched_getcpu()
#include <stdio.h>
#include <stdarg.h>
#include <pthread.h>
#include <sched.h>
#include <assert.h>
#include <sys/sysinfo.h> // For get_nprocs()

#define THREADS 100
#define ITERATIONS 1000000

// Mutex for synchronizing printf output
pthread_mutex_t print_lock = PTHREAD_MUTEX_INITIALIZER;

/** printf_sync - A thread-safe printf function
 *  @fmt: The format string for printf
 *  @...: The values to format and print
 *
 *  This function ensures that printf is thread-safe by using a mutex to lock the output
 *  buffer while printing. This is important in multi-threaded or multi-processed applications
 *  where multiple threads or processes may attempt to write to stdout simultaneously.
 *  This function also flushes the output buffer immediately to ensure that the output is consistent
 *  across threads or processes.
 */
void printf_sync(const char *fmt, ...)
{
    // Lock the mutex to ensure that only one thread can print at a time
    pthread_mutex_lock(&print_lock);
    va_list args;
    va_start(args, fmt);
    vprintf(fmt, args);
    va_end(args);
    // Flush the output buffer to ensure immediate display
    fflush(stdout);
    pthread_mutex_unlock(&print_lock);
}

void *worker(void *rank_p)
{
    // Cast the void pointer to an int pointer and dereference it to get the thread rank (not id)
    int rank = *(int *)rank_p;
    // Get the CPU on which this thread is running
    int cpu = sched_getcpu(); 
    // Print a message indicating the worker thread's rank
    printf_sync("Worker thread %d, running on CPU %d\n", rank, cpu);

    // Set the CPU affinity of half the threads to cpu 0 and the other half to cpu 1
    cpu_set_t cpuset;
    CPU_ZERO(&cpuset); // Initialize the CPU set
    if (rank < THREADS / 2)
    {
        CPU_SET(0, &cpuset); // Set the CPU affinity to CPU 0 for the first half of the threads
    }
    else
    {
        CPU_SET(1, &cpuset); // Set the CPU affinity to CPU 1 for the second half of the threads
    }
    // Set the CPU affinity for the current thread
    sched_setaffinity(0, sizeof(cpuset), &cpuset); // Set the CPU affinity to CPU 0 for the first half of the threads

    // Simulate some work by the worker thread
    for (int i = 0; i < ITERATIONS; i++)
    {
        // Do some computation
        for (int j = 0; j < 1000; i++)
        {
            // do nothing, just simulate work
        }
        int new_cpu = sched_getcpu(); // Get the CPU again
        if (new_cpu != cpu)           // Check if the CPU has changed
        {
            printf_sync("Worker thread %d moved from CPU %d to CPU %d\n", rank, cpu, new_cpu);
            cpu = new_cpu; // Update the CPU variable
        }
    }
    return NULL;
}

int main()
{
    // Create an array of worker threads
    pthread_t threads[THREADS];
    // Create an array to hold thread ranks
    int thread_ranks[THREADS];
    // Available logical cores
    int logical_cores = get_nprocs(); // Get the number of available logical cores
    assert(logical_cores > 1);        // Ensure that we have at least two logical cores
    // Create and start each worker thread
    for (int i = 0; i < THREADS; i++)
    {
        thread_ranks[i] = i;
        if (pthread_create(&threads[i], NULL, worker, &thread_ranks[i]) != 0)
        {
            perror("Failed to create thread");
            return 1;
        }
    }
    // Wait for all worker threads to finish
    for (int i = 0; i < THREADS; i++)
    {
        pthread_join(threads[i], NULL);
    }
    return 0;
}