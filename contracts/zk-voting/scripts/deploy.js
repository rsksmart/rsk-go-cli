const { ethers } = require("hardhat");

async function main() {
  console.log("Deploying VotingWithZK contract...");

  const VotingWithZK = await ethers.getContractFactory("VotingWithZK");
  const votingContract = await VotingWithZK.deploy();

  await votingContract.waitForDeployment();

  console.log("VotingWithZK deployed to:", await votingContract.getAddress());
}

main()
  .then(() => process.exit(0))
  .catch((error) => {
    console.error(error);
    process.exit(1);
  });