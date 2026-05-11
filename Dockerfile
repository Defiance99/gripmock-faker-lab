FROM bavix/gripmock:3.10.0

EXPOSE 4770 4771

CMD ["--stub=/stubs", "--imports=/proto", "/proto/debug/faker.proto"]
