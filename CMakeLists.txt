cmake_minimum_required(VERSION 3.5.0 FATAL_ERROR)
project(taglib_wasm)

set(CMAKE_BUILD_TYPE Release)
set(CMAKE_EXPORT_COMPILE_COMMANDS ON)
set(WITH_ZLIB OFF)
set(BUILD_SHARED_LIBS OFF)
set(BUILD_TESTING OFF)
set(utf8cpp_INCLUDE_DIR "${CMAKE_CURRENT_SOURCE_DIR}/utf8-nothrow" CACHE PATH "" FORCE)

add_compile_options($<$<COMPILE_LANGUAGE:CXX>:-include${CMAKE_CURRENT_SOURCE_DIR}/large-file/stdio64.h>)

add_subdirectory(
  taglib
)
include_directories(
  taglib/taglib
  taglib/taglib/toolkit
)

add_executable(taglib taglib.cpp)
set_target_properties(taglib PROPERTIES SUFFIX ".wasm")
target_compile_options(taglib PRIVATE --target=wasm32-wasi -g0 -O2)
target_link_options(taglib PRIVATE -Wl,--allow-undefined -mexec-model=reactor)
target_link_libraries(taglib PRIVATE tag)
