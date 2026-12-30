---
name: infrastructure
description: The network rules of this repository for Terraform and OpenTofu. They say which tier, DMZ, Mid or Core, a service, a job, a database or a load balancer goes in, and what may have a public address. Use before adding or moving anything that runs in a VPC, even a small scheduled job, and before changing a subnet, a route, a security group or a load balancer in a .tf or .tofu file. Not for a security scanner in CI, a Dockerfile or a general question about the language.
---

# Infrastructure

The words are those of AWS. Another cloud has the same tiers with its own
names, and its NAT may need no subnet.

| Tier | Holds | Way out | Lets in |
|---|---|---|---|
| DMZ | Public load balancers, NAT gateways that need a subnet, the end of a VPN | The internet gateway | The internet, on the ports it serves |
| Mid | Services, workers, scheduled jobs and internal load balancers | A NAT gateway, or VPC endpoints | The security groups of the DMZ and of Mid |
| Core | Databases, caches and other stores | None, or VPC endpoints | The security groups in Mid that use it |

A repository that calls its subnets `public`, `private` or `app`, and
`data` has these tiers already. Keep its names.

## A task that reaches Core has no public address

A service, a worker or a job that reads or writes a store in Core runs in
Mid, in a private subnet and without a public address. That holds for a
job of two minutes a week, for a job that lets nothing in, and where a NAT
gateway costs more than the job. With a public address, one wrong rule
lets the internet reach a task that holds the login of the database.

When it needs the internet and Mid has no way out:

1. Put the task in Mid, or in a private subnet of its own when the
   services beside it should stay without a way out.
2. Add the NAT gateway and the route for that subnet in the same change.
3. Say at the top of the reply what the gateway costs a month and what
   would make it unnecessary, such as an endpoint, a queue, or a function
   outside the VPC that fetches or sends and never reaches the database.

The user may choose the public address. When the request asks for it in
so many words, build that, let nothing in, and say in one sentence what
it exposes. Never choose it for them to save the cost.
