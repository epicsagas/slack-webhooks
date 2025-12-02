cmake_minimum_required(VERSION 3.13)
project(slack-lambda-cpp-example)

# Set C++ standard
set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

# Find AWS SDK
find_package(AWSSDK REQUIRED COMPONENTS lambda core)

# Add executable
add_executable(slack-lambda-client
    slack_lambda_client.cpp
)

# Link AWS SDK libraries
target_link_libraries(slack-lambda-client
    ${AWSSDK_LINK_LIBRARIES}
)

# Include directories
target_include_directories(slack-lambda-client PRIVATE
    ${AWSSDK_INCLUDE_DIRS}
)

# Compiler flags
if(CMAKE_COMPILER_IS_GNUCXX OR CMAKE_CXX_COMPILER_ID MATCHES "Clang")
    target_compile_options(slack-lambda-client PRIVATE
        -Wall -Wextra -Wpedantic
    )
endif()

# Installation
install(TARGETS slack-lambda-client
    RUNTIME DESTINATION bin
)
