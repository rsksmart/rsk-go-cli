// Deploy script for VotingWithZK contract
const hre = require("hardhat");
const crypto = require("crypto");

async function main() {
  console.log("Deploying VotingWithZK contract to Rootstock...\n");

  // Get deployer account
  const [deployer] = await hre.ethers.getSigners();
  console.log("Deploying with account:", deployer.address);
  console.log("Account balance:", (await deployer.provider.getBalance(deployer.address)).toString(), "\n");

  // Generate a demo voters Merkle root
  // In production, this would be computed from actual voter commitments
  const votersRoot = "0x" + crypto.randomBytes(32).toString("hex");
  console.log("Voters Merkle Root:", votersRoot);

  // Number of voting choices
  const numChoices = 3;
  console.log("Number of choices:", numChoices);

  // Deploy contract
  console.log("\nDeploying contract...");
  const VotingWithZK = await hre.ethers.getContractFactory("VotingWithZK");
  const voting = await VotingWithZK.deploy(votersRoot, numChoices);

  await voting.waitForDeployment();
  const address = await voting.getAddress();

  console.log("\n✅ VotingWithZK deployed successfully!");
  console.log("Contract address:", address);
  console.log("Voters root:", votersRoot);
  console.log("Max choices:", numChoices);

  // Wait for block confirmations
  console.log("\nWaiting for block confirmations...");
  await voting.deploymentTransaction().wait(3);

  console.log("\n📋 Next steps:");
  console.log("1. Save the contract address for use with the CLI:");
  console.log(`   export CONTRACT_ADDR=${address}`);
  console.log("\n2. Generate a ZK proof:");
  console.log("   ./rsk-zk-cli zk generate --circuit vote \\");
  console.log("     --witness examples/inputs/vote-witness.json \\");
  console.log("     --public examples/inputs/vote-public.json \\");
  console.log("     --out proof.json");
  console.log("\n3. Submit your vote:");
  console.log("   ./rsk-zk-cli zk bridge vote \\");
  console.log(`     --contract ${address} \\`);
  console.log("     --proof proof.json \\");
  console.log("     --public proof.json.public.json \\");
  console.log("     --rpc <YOUR_RPC_URL> \\");
  console.log("     --private-key <YOUR_PRIVATE_KEY>");

  // Verify contract on explorer (if on testnet/mainnet)
  const network = hre.network.name;
  if (network !== "hardhat" && network !== "localhost" && network !== "rskRegtest") {
    console.log("\n📝 To verify the contract on the explorer:");
    console.log(`   npx hardhat verify --network ${network} ${address} ${votersRoot} ${numChoices}`);
  }

  console.log("\n✨ Deployment complete!\n");
}

main()
  .then(() => process.exit(0))
  .catch((error) => {
    console.error(error);
    process.exit(1);
  });
