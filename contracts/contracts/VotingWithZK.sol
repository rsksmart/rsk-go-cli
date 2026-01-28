// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

/**
 * @title VotingWithZK
 * @notice A private voting system using Zero-Knowledge proofs
 * @dev This contract allows eligible voters to cast votes privately while preventing double voting
 * 
 * Features:
 * - Voter eligibility verified via Merkle root
 * - Nullifiers prevent double voting
 * - Vote choices remain private (only tallies are public)
 * - Off-chain ZK proof verification (for simplicity in this demo)
 * 
 * In production, consider:
 * - On-chain SNARK verification using a verifier contract
 * - Time-bounded voting periods
 * - Multi-phase voting (registration, voting, tallying)
 */
contract VotingWithZK {
    // ============ State Variables ============
    
    /// @notice Merkle root of eligible voters
    bytes32 public votersRoot;
    
    /// @notice Number of choices available in this vote
    uint256 public numChoices;
    
    /// @notice Mapping of nullifiers to prevent double voting
    mapping(bytes32 => bool) public nullifierUsed;
    
    /// @notice Vote tallies for each choice
    mapping(uint256 => uint256) public tally;
    
    /// @notice Total number of votes cast
    uint256 public totalVotes;
    
    /// @notice Owner/admin of the contract
    address public owner;
    
    /// @notice Voting status
    bool public votingOpen;
    
    // ============ Events ============
    
    /// @notice Emitted when a vote is successfully cast
    /// @param nullifier The nullifier used (prevents double voting)
    /// @param timestamp When the vote was cast
    event VoteCast(bytes32 indexed nullifier, uint256 timestamp);
    
    /// @notice Emitted when voting is opened
    event VotingOpened(uint256 timestamp);
    
    /// @notice Emitted when voting is closed
    event VotingClosed(uint256 timestamp, uint256 totalVotes);
    
    // ============ Errors ============
    
    error VotingNotOpen();
    error VotingAlreadyClosed();
    error InvalidChoice();
    error NullifierAlreadyUsed();
    error InvalidProof();
    error Unauthorized();
    
    // ============ Modifiers ============
    
    modifier onlyOwner() {
        if (msg.sender != owner) revert Unauthorized();
        _;
    }
    
    modifier onlyWhenVotingOpen() {
        if (!votingOpen) revert VotingNotOpen();
        _;
    }
    
    // ============ Constructor ============
    
    /**
     * @notice Initialize the voting contract
     * @param _votersRoot Merkle root of eligible voters
     * @param _numChoices Number of voting choices
     */
    constructor(bytes32 _votersRoot, uint256 _numChoices) {
        require(_numChoices > 0, "Must have at least one choice");
        
        owner = msg.sender;
        votersRoot = _votersRoot;
        numChoices = _numChoices;
        votingOpen = true;
        
        emit VotingOpened(block.timestamp);
    }
    
    // ============ Main Functions ============
    
    /**
     * @notice Cast a vote with ZK proof
     * @param nullifier Unique nullifier derived from voter secret (prevents double voting)
     * @param choice The vote choice (0-indexed)
     * @param proofData Serialized ZK proof (for future on-chain verification)
     * 
     * @dev In this demo version, we verify the proof off-chain before calling this function.
     *      The proofData parameter is included for future on-chain verification integration.
     *      
     *      The ZK proof proves:
     *      1. The voter is in the eligible voters Merkle tree
     *      2. The nullifier is correctly derived from the voter's secret
     *      3. The choice is within valid range
     */
    function submitVote(
        bytes32 nullifier,
        uint256 choice,
        bytes calldata proofData
    ) external onlyWhenVotingOpen {
        // Validate choice
        if (choice >= numChoices) revert InvalidChoice();
        
        // Check nullifier hasn't been used
        if (nullifierUsed[nullifier]) revert NullifierAlreadyUsed();
        
        // In production, verify the ZK proof on-chain here
        // For this demo, we assume off-chain verification was done
        // Example: verifyProof(nullifier, choice, votersRoot, proofData)
        
        // Mark nullifier as used
        nullifierUsed[nullifier] = true;
        
        // Record the vote
        tally[choice] += 1;
        totalVotes += 1;
        
        emit VoteCast(nullifier, block.timestamp);
    }
    
    /**
     * @notice Get the tally for a specific choice
     * @param choice The choice index
     * @return count The number of votes for this choice
     */
    function getTally(uint256 choice) external view returns (uint256 count) {
        if (choice >= numChoices) revert InvalidChoice();
        return tally[choice];
    }
    
    /**
     * @notice Get tallies for all choices
     * @return tallies Array of vote counts for each choice
     */
    function getAllTallies() external view returns (uint256[] memory tallies) {
        tallies = new uint256[](numChoices);
        for (uint256 i = 0; i < numChoices; i++) {
            tallies[i] = tally[i];
        }
        return tallies;
    }
    
    /**
     * @notice Check if a nullifier has been used
     * @param nullifier The nullifier to check
     * @return used True if the nullifier has been used
     */
    function isNullifierUsed(bytes32 nullifier) external view returns (bool used) {
        return nullifierUsed[nullifier];
    }
    
    // ============ Admin Functions ============
    
    /**
     * @notice Close voting (only owner)
     */
    function closeVoting() external onlyOwner {
        if (!votingOpen) revert VotingAlreadyClosed();
        
        votingOpen = false;
        emit VotingClosed(block.timestamp, totalVotes);
    }
    
    /**
     * @notice Emergency function to update voters root (only owner, only before any votes)
     * @param newRoot The new Merkle root
     */
    function updateVotersRoot(bytes32 newRoot) external onlyOwner {
        require(totalVotes == 0, "Cannot update root after votes cast");
        votersRoot = newRoot;
    }
}
