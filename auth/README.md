Auth Service

Originally we had a separate db/ subdirectory. I decided to flatten the db implementation until we are forced to create a subdirectory.

The reason for this is that the service layer defines the User type. This type is then imported and implemented at the service layer. Keeping the db implementation in the auth package prevented a complicated type sharing pattern between two packages.

The auth service also contains the token directory. All JWT functionality has been abstracted into the token directory.
