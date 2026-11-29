cmake_minimum_required(VERSION 3.10)
project(advent-of-code-2026 VERSION 1.0 LANGUAGES C)

set(CMAKE_C_STANDARD 11)
set(CMAKE_C_STANDARD_REQUIRED ON)
set(CMAKE_EXPORT_COMPILE_COMMANDS ON)

include_directories(include)

add_executable(advent-of-code-2026
    src/main.c
)

target_compile_options(advent-of-code-2026 PRIVATE
    -Wall
    -Wextra
    -Wpedantic
)

# Optional: Enable testing
enable_testing()
add_subdirectory(tests)
