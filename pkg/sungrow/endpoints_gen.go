// Code generated from api.txt by go generate; DO NOT EDIT.

package sungrow

import (
	"context"
	"encoding/json"
)

const (
	AliSmsServiceMsgDownwardStatusReceipt                       Endpoint = "/v1/messageService/msgDownwardStatusReceipt"
	AppServiceAcceptPsSharing                                   Endpoint = "/v1/powerStationService/acceptPsSharing"
	AppServiceActivateEmail                                     Endpoint = "/v1/userService/activateEmail"
	AppServiceAddConfig                                         Endpoint = "/devDataHandleService/addConfig"
	AppServiceAddDeviceRepair                                   Endpoint = "/v1/devService/addDeviceRepair"
	AppServiceAddDeviceToStructureForHousehold                  Endpoint = "/devDataHandleService/addDeviceToStructureForHousehold"
	AppServiceAddDeviceToStructureForHouseholdByPsIdS           Endpoint = "/devDataHandleService/addDeviceToStructureForHouseholdByPsIdS"
	AppServiceAddFault                                          Endpoint = "/v1/faultService/addFault"
	AppServiceAddFaultOrder                                     Endpoint = "/v1/faultService/addFaultOrder"
	AppServiceAddFaultPlan                                      Endpoint = "/v1/faultService/addFaultPlan"
	AppServiceAddFaultRepairSteps                               Endpoint = "/v1/faultService/addFaultRepairSteps"
	AppServiceAddHouseholdEvaluation                            Endpoint = "/v1/faultService/addHouseholdEvaluation"
	AppServiceAddHouseholdLeaveMessage                          Endpoint = "/v1/faultService/addHouseholdLeaveMessage"
	AppServiceAddHouseholdOpinionFeedback                       Endpoint = "/v1/faultService/addHouseholdOpinionFeedback"
	AppServiceAddHouseholdWorkOrder                             Endpoint = "/v1/faultService/addHouseholdWorkOrder"
	AppServiceAddOnDutyInfo                                     Endpoint = "/v1/otherService/addOnDutyInfo"
	AppServiceAddOperRule                                       Endpoint = "/v1/faultService/addOperRule"
	AppServiceAddOrDelPsStructure                               Endpoint = "/v1/devService/addOrDelPsStructure"
	AppServiceAddOrderStep                                      Endpoint = "/v1/faultService/addOrderStep"
	AppServiceAddPowerStationForHousehold                       Endpoint = "/v1/powerStationService/addPowerStationForHousehold"
	AppServiceAddPowerStationInfo                               Endpoint = "/v1/powerStationService/addPowerStationInfo"
	AppServiceAddReportConfigEmail                              Endpoint = "/v1/reportService/addReportConfigEmail"
	AppServiceAddSysAdvancedParam                               Endpoint = "/v1/devService/addSysAdvancedParam"
	AppServiceAddSysOrgNew                                      Endpoint = "/v1/otherService/addSysOrgNew"
	AppServiceAliPayAppTest                                     Endpoint = "/onlinepay/aliPayAppTest"
	AppServiceAuditOperRule                                     Endpoint = "/v1/faultService/auditOperRule"
	AppServiceBatchAddStationBySn                               Endpoint = "/v1/powerStationService/batchAddStationBySn"
	AppServiceBatchImportSN                                     Endpoint = "/v1/devService/batchImportSN"
	AppServiceBatchInsertUserAndOrg                             Endpoint = "/v1/userService/batchInsertUserAndOrg"
	AppServiceBatchModifyDevicesInfoAndPropertis                Endpoint = "/v1/devService/batchModifyDevicesInfoAndPropertis"
	AppServiceBatchProcessPlantReport                           Endpoint = "/v1/powerStationService/batchProcessPlantReport"
	AppServiceBatchUpdateDeviceSim                              Endpoint = "/v1/devService/batchUpdateDeviceSim"
	AppServiceBatchUpdateUserIsAgreeGdpr                        Endpoint = "/v1/userService/batchUpdateUserIsAgreeGdpr"
	AppServiceBoundMobilePhone                                  Endpoint = "/v1/userService/boundMobilePhone"
	AppServiceBoundUserMail                                     Endpoint = "/v1/userService/boundUserMail"
	AppServiceCaculateDeviceInputDiscrete                       Endpoint = "/v1/devService/caculateDeviceInputDiscrete"
	AppServiceCalculateDeviceDiscrete                           Endpoint = "/v1/devService/calculateDeviceDiscrete"
	AppServiceCalculateInitialCompensationData                  Endpoint = "/v1/powerStationService/calculateInitialCompensationData"
	AppServiceCancelDeliverMail                                 Endpoint = "/v1/messageService/cancelDeliverMail"
	AppServiceCancelOrderScan                                   Endpoint = "/v1/devService/cancelOrderScan"
	AppServiceCancelParamSetTask                                Endpoint = "/v1/devService/cancelParamSetTask"
	AppServiceCancelPsSharing                                   Endpoint = "/v1/powerStationService/cancelPsSharing"
	AppServiceCancelRechargeOrder                               Endpoint = "/onlinepay/cancelRechargeOrder"
	AppServiceChangRechargeOrderToCancel                        Endpoint = "/onlinepay/changRechargeOrderToCancel"
	AppServiceChangeHouseholdUser2Installer                     Endpoint = "/v1/orgService/changeHouseholdUser2Installer"
	AppServiceChangeRemoteParam                                 Endpoint = "/v1/devService/changeRemoteParam"
	AppServiceCheckDealerOrgCode                                Endpoint = "/v1/orgService/checkDealerOrgCode"
	AppServiceCheckDevSnIsBelongsToUser                         Endpoint = "/v1/userService/checkDevSnIsBelongsToUser"
	AppServiceCheckInverterResult                               Endpoint = "/v1/devService/checkInverterResult"
	AppServiceCheckIsCanDoParamSet                              Endpoint = "/v1/devService/checkIsCanDoParamSet"
	AppServiceCheckIsIvScan                                     Endpoint = "/v1/devService/checkIsIvScan"
	AppServiceCheckOssObjectExist                               Endpoint = "/v1/commonService/checkOssObjectExist"
	AppServiceCheckServiceIsConnect                             Endpoint = "/v1/commonService/checkServiceIsConnect"
	AppServiceCheckTechnicalParameters                          Endpoint = "/v1/devService/checkTechnicalParameters"
	AppServiceCheckUnitStatus                                   Endpoint = "/v1/devService/checkUnitStatus"
	AppServiceCheckUpRechargeDevicePaying                       Endpoint = "/onlinepay/checkUpRechargeDevicePaying"
	AppServiceCheckUserAccountUnique                            Endpoint = "/v1/userService/checkUserAccountUnique"
	AppServiceCheckUserAccountUniqueAll                         Endpoint = "/v1/userService/checkUserAccountUniqueAll"
	AppServiceCheckUserInfoUnique                               Endpoint = "/v1/userService/checkUserInfoUnique"
	AppServiceCheckUserIsExist                                  Endpoint = "/v1/userService/checkUserIsExist"
	AppServiceCheckUserListIsExist                              Endpoint = "/v1/userService/checkUserListIsExist"
	AppServiceCheckUserPassword                                 Endpoint = "/v1/userService/checkUserPassword"
	AppServiceCloudDeploymentRecord                             Endpoint = "/v1/commonService/cloudDeploymentRecord"
	AppServiceComfirmParamModel                                 Endpoint = "/v1/devService/comfirmParamModel"
	AppServiceCommunicationModuleDetail                         Endpoint = "/v1/devService/communicationModuleDetail"
	AppServiceCompareValidateCode                               Endpoint = "/v1/userService/compareValidateCode"
	AppServiceComponentInfo2Cloud                               Endpoint = "/v1/devService/componentInfo2Cloud"
	AppServiceConfirmFault                                      Endpoint = "/v1/faultService/confirmFault"
	AppServiceConfirmIvFault                                    Endpoint = "/v1/devService/confirmIvFault"
	AppServiceConfirmReportConfig                               Endpoint = "/v1/reportService/confirmReportConfig"
	AppServiceCreateAppkeyInfo                                  Endpoint = "/v1/userService/createAppkeyInfo"
	AppServiceCreateRenewInvoice                                Endpoint = "/onlinepay/createRenewInvoice"
	AppServiceDealCommandReply                                  Endpoint = "/devDataHandleService/dealCommandReply"
	AppServiceDealDeletePsFailPsDelete                          Endpoint = "/v1/powerStationService/dealDeletePsFailPsDelete"
	AppServiceDealFailRemoteUpgradeSubTasks                     Endpoint = "/v1/devService/dealFailRemoteUpgradeSubTasks"
	AppServiceDealFailRemoteUpgradeTasks                        Endpoint = "/v1/devService/dealFailRemoteUpgradeTasks"
	AppServiceDealFaultOrder                                    Endpoint = "/v1/faultService/dealFaultOrder"
	AppServiceDealGroupStringDisableOrEnable                    Endpoint = "/v1/devService/dealGroupStringDisableOrEnable"
	AppServiceDealNumberOfServiceCalls2Mysql                    Endpoint = "/v1/commonService/dealNumberOfServiceCalls2Mysql"
	AppServiceDealParamSettingAfterComplete                     Endpoint = "/v1/devService/dealParamSettingAfterComplete"
	AppServiceDealPsDataSupplement                              Endpoint = "/v1/powerStationService/dealPsDataSupplement"
	AppServiceDealPsReportEmailSend                             Endpoint = "/v1/reportService/dealPsReportEmailSend"
	AppServiceDealRemoteUpgrade                                 Endpoint = "/v1/devService/dealRemoteUpgrade"
	AppServiceDealSnElectrifyCheck                              Endpoint = "/v1/devService/dealSnElectrifyCheck"
	AppServiceDealSysDeviceSimFlowInfo                          Endpoint = "/v1/devService/dealSysDeviceSimFlowInfo"
	AppServiceDealSysDeviceSimInfo                              Endpoint = "/v1/devService/dealSysDeviceSimInfo"
	AppServiceDefiniteTimeDealSnExpRemind                       Endpoint = "/v1/devService/definiteTimeDealSnExpRemind"
	AppServiceDefiniteTimeDealSnStatus                          Endpoint = "/v1/devService/definiteTimeDealSnStatus"
	AppServiceDelDeviceRepair                                   Endpoint = "/v1/devService/delDeviceRepair"
	AppServiceDelOperRule                                       Endpoint = "/v1/faultService/delOperRule"
	AppServiceDelayCallApiResidueTimes                          Endpoint = "/v1/commonService/delayCallApiResidueTimes"
	AppServiceDeleteComponent                                   Endpoint = "/v1/devService/deleteComponent"
	AppServiceDeleteCustomerEmployee                            Endpoint = "/v1/devService/deleteCustomerEmployee"
	AppServiceDeleteDeviceAccount                               Endpoint = "/v1/devService/deleteDeviceAccount"
	AppServiceDeleteDeviceSimById                               Endpoint = "/v1/devService/deleteDeviceSimById"
	AppServiceDeleteElectricitySettlementData                   Endpoint = "/v1/otherService/deleteElectricitySettlementData"
	AppServiceDeleteFaultPlan                                   Endpoint = "/v1/faultService/deleteFaultPlan"
	AppServiceDeleteFirmwareFiles                               Endpoint = "/v1/commonService/deleteFirmwareFiles"
	AppServiceDeleteHouseholdEvaluation                         Endpoint = "/v1/faultService/deleteHouseholdEvaluation"
	AppServiceDeleteHouseholdLeaveMessage                       Endpoint = "/v1/faultService/deleteHouseholdLeaveMessage"
	AppServiceDeleteHouseholdWorkOrder                          Endpoint = "/v1/faultService/deleteHouseholdWorkOrder"
	AppServiceDeleteInverterSnInChnnl                           Endpoint = "/devDataHandleService/deleteInverterSnInChnnl"
	AppServiceDeleteModuleLog                                   Endpoint = "/integrationService/deleteModuleLog"
	AppServiceDeleteOnDutyInfo                                  Endpoint = "/v1/otherService/deleteOnDutyInfo"
	AppServiceDeleteOperateBillFile                             Endpoint = "/v1/faultService/deleteOperateBillFile"
	AppServiceDeleteOssObject                                   Endpoint = "/v1/commonService/deleteOssObject"
	AppServiceDeletePowerDevicePointById                        Endpoint = "/v1/reportService/deletePowerDevicePointById"
	AppServiceDeletePowerPicture                                Endpoint = "/v1/powerStationService/deletePowerPicture"
	AppServiceDeletePowerRobotInfoBySnAndPsId                   Endpoint = "/v1/devService/deletePowerRobotInfoBySnAndPsId"
	AppServiceDeletePowerRobotSweepStrategy                     Endpoint = "/v1/devService/deletePowerRobotSweepStrategy"
	AppServiceDeleteProductionData                              Endpoint = "/v1/devService/deleteProductionData"
	AppServiceDeletePs                                          Endpoint = "/v1/powerStationService/deletePs"
	AppServiceDeleteRechargeOrder                               Endpoint = "/onlinepay/deleteRechargeOrder"
	AppServiceDeleteRegularlyConnectionInfo                     Endpoint = "/v1/commonService/deleteRegularlyConnectionInfo"
	AppServiceDeleteReportConfigEmailAddr                       Endpoint = "/v1/reportService/deleteReportConfigEmailAddr"
	AppServiceDeleteSysAdvancedParam                            Endpoint = "/v1/devService/deleteSysAdvancedParam"
	AppServiceDeleteSysOrgNew                                   Endpoint = "/v1/otherService/deleteSysOrgNew"
	AppServiceDeleteTemplate                                    Endpoint = "/v1/devService/deleteTemplate"
	AppServiceDeleteUserInfoAllByUserId                         Endpoint = "/v1/userService/deleteUserInfoAllByUserId"
	AppServiceDeviceInputDiscreteDeleteTime                     Endpoint = "/v1/devService/deviceInputDiscreteDeleteTime"
	AppServiceDeviceInputDiscreteGetTime                        Endpoint = "/v1/devService/deviceInputDiscreteGetTime"
	AppServiceDeviceInputDiscreteInsertTime                     Endpoint = "/v1/devService/deviceInputDiscreteInsertTime"
	AppServiceDeviceInputDiscreteUpdateTime                     Endpoint = "/v1/devService/deviceInputDiscreteUpdateTime"
	AppServiceDevicePointsDataFromMySql                         Endpoint = "/v1/devService/devicePointsDataFromMySql"
	AppServiceDeviceReplace                                     Endpoint = "/v1/devService/deviceReplace"
	AppServiceEditDeviceRepair                                  Endpoint = "/v1/devService/editDeviceRepair"
	AppServiceEditOperRule                                      Endpoint = "/v1/faultService/editOperRule"
	AppServiceEnergyPovertyAlleviation                          Endpoint = "/v1/orgService/energyPovertyAlleviation"
	AppServiceEnergyTrend                                       Endpoint = "/v1/powerStationService/energyTrend"
	AppServiceExportParamSettingValPDF                          Endpoint = "/v1/devService/exportParamSettingValPDF"
	AppServiceExportPlantReportPDF                              Endpoint = "/v1/powerStationService/exportPlantReportPDF"
	AppServiceFaultAutoClose                                    Endpoint = "/v1/faultService/faultAutoClose"
	AppServiceFaultCloseRemindOrderHandler                      Endpoint = "/v1/faultService/faultCloseRemindOrderHandler"
	AppServiceFindCodeValueList                                 Endpoint = "/v1/commonService/findCodeValueList"
	AppServiceFindEmgOrgInfo                                    Endpoint = "/v1/otherService/findEmgOrgInfo"
	AppServiceFindEnvironmentInfo                               Endpoint = "/v1/devService/findEnvironmentInfo"
	AppServiceFindFromHbaseAndRedis                             Endpoint = "/v1/commonService/findFromHbaseAndRedis"
	AppServiceFindInfoByuuid                                    Endpoint = "/v1/devService/findInfoByuuid"
	AppServiceFindLossAnalysisList                              Endpoint = "/v1/powerStationService/findLossAnalysisList"
	AppServiceFindOnDutyInfo                                    Endpoint = "/v1/otherService/findOnDutyInfo"
	AppServiceFindPsType                                        Endpoint = "/v1/powerStationService/findPsType"
	AppServiceFindSingleStationPR                               Endpoint = "/v1/powerStationService/findSingleStationPR"
	AppServiceFindUserPassword                                  Endpoint = "/v1/devService/findUserPassword"
	AppServiceGenTLSUserSigByUserAccount                        Endpoint = "/v1/userService/genTLSUserSigByUserAccount"
	AppServiceGenerateRandomPassword                            Endpoint = "/v1/userService/generateRandomPassword"
	AppServiceGetAPIServiceInfo                                 Endpoint = "/v1/commonService/getAPIServiceInfo"
	AppServiceGetAccessedPermission                             Endpoint = "/v1/commonService/getAccessedPermission"
	AppServiceGetAllDeviceByPsId                                Endpoint = "/v1/devService/getAllDeviceByPsId"
	AppServiceGetAllPowerDeviceSetName                          Endpoint = "/v1/devService/getAllPowerDeviceSetName"
	AppServiceGetAllPowerRobotViewInfoByPsId                    Endpoint = "/v1/devService/getAllPowerRobotViewInfoByPsId"
	AppServiceGetAllPsIdByOrgIds                                Endpoint = "/v1/devService/getAllPsIdByOrgIds"
	AppServiceGetAllUserRemindCount                             Endpoint = "/v1/devService/getAllUserRemindCount"
	AppServiceGetAndOutletsAndUnit                              Endpoint = "/v1/devService/getAndOutletsAndUnit"
	AppServiceGetApiCallsForAppkeys                             Endpoint = "/v1/commonService/getApiCallsForAppkeys"
	AppServiceGetAreaInfoCodeByCounty                           Endpoint = "/v1/commonService/getAreaInfoCodeByCounty"
	AppServiceGetAreaList                                       Endpoint = "/v1/powerStationService/getAreaList"
	AppServiceGetAutoCreatePowerStation                         Endpoint = "/v1/powerStationService/getAutoCreatePowerStation"
	AppServiceGetBackReadValue                                  Endpoint = "/v1/devService/getBackReadValue"
	AppServiceGetBatchNewestPointData                           Endpoint = "/v1/devService/getBatchNewestPointData"
	AppServiceGetCallApiResidueTimes                            Endpoint = "/v1/commonService/getCallApiResidueTimes"
	AppServiceGetChangedPsListByTime                            Endpoint = "/v1/powerStationService/getChangedPsListByTime"
	AppServiceGetChnnlListByPsId                                Endpoint = "/v1/devService/getChnnlListByPsId"
	AppServiceGetCloudList                                      Endpoint = "/v1/commonService/getCloudList"
	AppServiceGetCloudServiceMappingConfig                      Endpoint = "/v1/commonService/getCloudServiceMappingConfig"
	AppServiceGetCommunicationDeviceConfigInfo                  Endpoint = "/v1/devService/getCommunicationDeviceConfigInfo"
	AppServiceGetCommunicationModuleMonitorData                 Endpoint = "/v1/devService/getCommunicationModuleMonitorData"
	AppServiceGetComponentModelFactory                          Endpoint = "/v1/devService/getComponentModelFactory"
	AppServiceGetConfigList                                     Endpoint = "/devDataHandleService/getConfigList"
	AppServiceGetConnectionInfoBySnAndLocalPort                 Endpoint = "/v1/commonService/getConnectionInfoBySnAndLocalPort"
	AppServiceGetCountDown                                      Endpoint = "/v1/devService/getCountDown"
	AppServiceGetCountryServiceInfo                             Endpoint = "/v1/commonService/getCountryServiceInfo"
	AppServiceGetCounty                                         Endpoint = "/v1/commonService/getCounty"
	AppServiceGetCustomerEmployee                               Endpoint = "/v1/devService/getCustomerEmployee"
	AppServiceGetCustomerList                                   Endpoint = "/v1/devService/getCustomerList"
	AppServiceGetDataFromHBase                                  Endpoint = "/v1/commonService/getDataFromHBase"
	AppServiceGetDataFromHbaseByRowKey                          Endpoint = "/v1/commonService/getDataFromHbaseByRowKey"
	AppServiceGetDevInstalledPowerByPsId                        Endpoint = "/v1/devService/getDevInstalledPowerByPsId"
	AppServiceGetDevRecord                                      Endpoint = "/v1/devService/getDevRecord"
	AppServiceGetDevRunRecordList                               Endpoint = "/v1/devService/getDevRunRecordList"
	AppServiceGetDevSimByList                                   Endpoint = "/v1/devService/getDevSimByList"
	AppServiceGetDevSimList                                     Endpoint = "/v1/devService/getDevSimList"
	AppServiceGetDeviceAccountById                              Endpoint = "/v1/devService/getDeviceAccountById"
	AppServiceGetDeviceFaultStatisticsData                      Endpoint = "/v1/devService/getDeviceFaultStatisticsData"
	AppServiceGetDeviceInfo                                     Endpoint = "/v1/devService/getDeviceInfo"
	AppServiceGetDeviceList                                     Endpoint = "/v1/devService/getDeviceList"
	AppServiceGetDeviceModelInfoList                            Endpoint = "/v1/devService/getDeviceModelInfoList"
	AppServiceGetDevicePointMinuteDataList                      Endpoint = "/v1/commonService/getDevicePointMinuteDataList"
	AppServiceGetDevicePoints                                   Endpoint = "/v1/devService/getDevicePoints"
	AppServiceGetDevicePropertys                                Endpoint = "/v1/devService/getDevicePropertys"
	AppServiceGetDeviceRepairDetail                             Endpoint = "/v1/devService/getDeviceRepairDetail"
	AppServiceGetDeviceTechBranchCount                          Endpoint = "/v1/devService/getDeviceTechBranchCount"
	AppServiceGetDeviceTypeInfoList                             Endpoint = "/v1/devService/getDeviceTypeInfoList"
	AppServiceGetDeviceTypeList                                 Endpoint = "/v1/devService/getDeviceTypeList"
	AppServiceGetDstInfo                                        Endpoint = "/v1/userService/getDstInfo"
	AppServiceGetElectricitySettlementData                      Endpoint = "/v1/otherService/getElectricitySettlementData"
	AppServiceGetElectricitySettlementDetailData                Endpoint = "/v1/otherService/getElectricitySettlementDetailData"
	AppServiceGetEncryptPublicKey                               Endpoint = "/v1/commonService/getEncryptPublicKey"
	AppServiceGetFaultCount                                     Endpoint = "/v1/faultService/getFaultCount"
	AppServiceGetFaultDetail                                    Endpoint = "/v1/faultService/getFaultDetail"
	AppServiceGetFaultMsgByFaultCode                            Endpoint = "/v1/faultService/getFaultMsgByFaultCode"
	AppServiceGetFaultMsgListByPageWithYYYYMM                   Endpoint = "/v1/faultService/getFaultMsgListByPageWithYYYYMM"
	AppServiceGetFaultMsgListWithYYYYMM                         Endpoint = "/v1/faultService/getFaultMsgListWithYYYYMM"
	AppServiceGetFaultPlanList                                  Endpoint = "/v1/faultService/getFaultPlanList"
	AppServiceGetFileOperationRecordOne                         Endpoint = "/v1/commonService/getFileOperationRecordOne"
	AppServiceGetFormulaFaultAnalyseList                        Endpoint = "/v1/powerStationService/getFormulaFaultAnalyseList"
	AppServiceGetGroupStringCheckResult                         Endpoint = "/v1/devService/getGroupStringCheckResult"
	AppServiceGetGroupStringCheckRule                           Endpoint = "/v1/devService/getGroupStringCheckRule"
	AppServiceGetHisData                                        Endpoint = "/v1/devService/getHisData"
	AppServiceGetHistoryInfo                                    Endpoint = "/v1/powerStationService/getHistoryInfo"
	AppServiceGetHouseholdEvaluation                            Endpoint = "/v1/faultService/getHouseholdEvaluation"
	AppServiceGetHouseholdLeaveMessage                          Endpoint = "/v1/faultService/getHouseholdLeaveMessage"
	AppServiceGetHouseholdOpinionFeedback                       Endpoint = "/v1/faultService/getHouseholdOpinionFeedback"
	AppServiceGetHouseholdPsInstallerByUserId                   Endpoint = "/v1/userService/getHouseholdPsInstallerByUserId"
	AppServiceGetHouseholdStoragePsReport                       Endpoint = "/v1/powerStationService/getHouseholdStoragePsReport"
	AppServiceGetHouseholdUserInfo                              Endpoint = "/v1/userService/getHouseholdUserInfo"
	AppServiceGetHouseholdWorkOrderInfo                         Endpoint = "/v1/faultService/getHouseholdWorkOrderInfo"
	AppServiceGetHouseholdWorkOrderList                         Endpoint = "/v1/faultService/getHouseholdWorkOrderList"
	AppServiceGetI18nConfigByType                               Endpoint = "/integrationService/i18nfile/getI18nConfigByType"
	AppServiceGetI18nFileInfo                                   Endpoint = "/integrationService/i18nfile/getI18nFileInfo"
	AppServiceGetI18nInfoByKey                                  Endpoint = "/integrationService/i18nfile/getI18nInfoByKey"
	AppServiceGetI18nVersion                                    Endpoint = "/integrationService/international/getI18nVersion"
	AppServiceGetIncomeSettingInfos                             Endpoint = "/v1/powerStationService/getIncomeSettingInfos"
	AppServiceGetInfoFromAMap                                   Endpoint = "/v1/commonService/getInfoFromAMap"
	AppServiceGetInfomationFromRedis                            Endpoint = "/v1/devService/getInfomationFromRedis"
	AppServiceGetInstallInfoList                                Endpoint = "/v1/orgService/getInstallInfoList"
	AppServiceGetInstallerInfoByDealerOrgCodeOrId               Endpoint = "/v1/orgService/getInstallerInfoByDealerOrgCodeOrId"
	AppServiceGetInvertDataList                                 Endpoint = "/v1/devService/getInvertDataList"
	AppServiceGetInverterDataCount                              Endpoint = "/v1/devService/getInverterDataCount"
	AppServiceGetInverterProcess                                Endpoint = "/v1/devService/getInverterProcess"
	AppServiceGetInverterUuidBytotalId                          Endpoint = "/v1/devService/getInverterUuidBytotalId"
	AppServiceGetIvEchartsData                                  Endpoint = "/v1/devService/getIvEchartsData"
	AppServiceGetIvEchartsDataById                              Endpoint = "/v1/devService/getIvEchartsDataById"
	AppServiceGetKpiInfo                                        Endpoint = "/v1/powerStationService/getKpiInfo"
	AppServiceGetListMiFromHBase                                Endpoint = "/v1/commonService/getListMiFromHBase"
	AppServiceGetMapInfo                                        Endpoint = "/v1/powerStationService/getMapInfo"
	AppServiceGetMapMiFromHBase                                 Endpoint = "/v1/commonService/getMapMiFromHBase"
	AppServiceGetMenuAndPrivileges                              Endpoint = "/v1/userService/getMenuAndPrivileges"
	AppServiceGetMicrogridEStoragePsReport                      Endpoint = "/v1/powerStationService/getMicrogridEStoragePsReport"
	AppServiceGetModuleLogInfo                                  Endpoint = "/integrationService/getModuleLogInfo"
	AppServiceGetModuleLogTaskList                              Endpoint = "/integrationService/getModuleLogTaskList"
	AppServiceGetNationProvJSON                                 Endpoint = "/v1/commonService/getNationProvJSON"
	AppServiceGetNeedOpAsynOpRecordList                         Endpoint = "/v1/commonService/getNeedOpAsynOpRecordList"
	AppServiceGetNoticeInfo                                     Endpoint = "/v1/otherService/getNoticeInfo"
	AppServiceGetNumberOfServiceCalls                           Endpoint = "/v1/commonService/getNumberOfServiceCalls"
	AppServiceGetOSSConfig                                      Endpoint = "/v1/commonService/getOSSConfig"
	AppServiceGetOperRuleDetail                                 Endpoint = "/v1/faultService/getOperRuleDetail"
	AppServiceGetOperateBillFileId                              Endpoint = "/v1/faultService/getOperateBillFileId"
	AppServiceGetOperateTicketForDetail                         Endpoint = "/v1/faultService/getOperateTicketForDetail"
	AppServiceGetOrCreateNetEaseUserToken                       Endpoint = "/v1/userService/getOrCreateNetEaseUserToken"
	AppServiceGetOrderDataList                                  Endpoint = "/v1/faultService/getOrderDataList"
	AppServiceGetOrderDataSql2                                  Endpoint = "/v1/devService/getOrderDataSql2"
	AppServiceGetOrderDatas                                     Endpoint = "/v1/devService/getOrderDatas"
	AppServiceGetOrderDetail                                    Endpoint = "/v1/faultService/getOrderDetail"
	AppServiceGetOrderStatistics                                Endpoint = "/v1/faultService/getOrderStatistics"
	AppServiceGetOrgIdNameByUserId                              Endpoint = "/v1/orgService/getOrgIdNameByUserId"
	AppServiceGetOrgInfoByDealerOrgCode                         Endpoint = "/v1/orgService/getOrgInfoByDealerOrgCode"
	AppServiceGetOrgListByName                                  Endpoint = "/v1/orgService/getOrgListByName"
	AppServiceGetOrgListByUserId                                Endpoint = "/v1/userService/getOrgListByUserId"
	AppServiceGetOrgListForUser                                 Endpoint = "/v1/orgService/getOrgListForUser"
	AppServiceGetOssObjectStream                                Endpoint = "/v1/commonService/getOssObjectStream"
	AppServiceGetOwnerFaultConfigList                           Endpoint = "/v1/faultService/getOwnerFaultConfigList"
	AppServiceGetPListinfoFromMysql                             Endpoint = "/v1/powerStationService/getPListinfoFromMysql"
	AppServiceGetParamSetTemplate4NewProtocol                   Endpoint = "/v1/devService/getParamSetTemplate4NewProtocol"
	AppServiceGetParamSetTemplatePointInfo                      Endpoint = "/v1/devService/getParamSetTemplatePointInfo"
	AppServiceGetParamterSettingBase                            Endpoint = "/v1/devService/getParamterSettingBase"
	AppServiceGetPhotoInfo                                      Endpoint = "/v1/otherService/getPhotoInfo"
	AppServiceGetPlanedOrNotPsList                              Endpoint = "/v1/faultService/getPlanedOrNotPsList"
	AppServiceGetPlantReportPDFList                             Endpoint = "/v1/powerStationService/getPlantReportPDFList"
	AppServiceGetPowerChargeSettingInfo                         Endpoint = "/v1/powerStationService/getPowerChargeSettingInfo"
	AppServiceGetPowerDeviceModelTechList                       Endpoint = "/v1/devService/getPowerDeviceModelTechList"
	AppServiceGetPowerDeviceModelTree                           Endpoint = "/v1/devService/getPowerDeviceModelTree"
	AppServiceGetPowerDevicePointInfo                           Endpoint = "/v1/reportService/getPowerDevicePointInfo"
	AppServiceGetPowerDevicePointNames                          Endpoint = "/v1/reportService/getPowerDevicePointNames"
	AppServiceGetPowerDeviceSetTaskDetailList                   Endpoint = "/v1/devService/getPowerDeviceSetTaskDetailList"
	AppServiceGetPowerDeviceSetTaskList                         Endpoint = "/v1/devService/getPowerDeviceSetTaskList"
	AppServiceGetPowerFormulaFaultAnalyse                       Endpoint = "/v1/powerStationService/getPowerFormulaFaultAnalyse"
	AppServiceGetPowerPictureList                               Endpoint = "/v1/powerStationService/getPowerPictureList"
	AppServiceGetPowerRobotInfoByRobotSn                        Endpoint = "/v1/devService/getPowerRobotInfoByRobotSn"
	AppServiceGetPowerRobotSweepAttrByPsId                      Endpoint = "/v1/devService/getPowerRobotSweepAttrByPsId"
	AppServiceGetPowerRobotSweepStrategy                        Endpoint = "/v1/devService/getPowerRobotSweepStrategy"
	AppServiceGetPowerRobotSweepStrategyList                    Endpoint = "/v1/devService/getPowerRobotSweepStrategyList"
	AppServiceGetPowerSettingCharges                            Endpoint = "/v1/powerStationService/getPowerSettingCharges"
	AppServiceGetPowerSettingHistoryRecords                     Endpoint = "/v1/powerStationService/getPowerSettingHistoryRecords"
	AppServiceGetPowerStationBasicInfo                          Endpoint = "/v1/powerStationService/getPowerStationBasicInfo"
	AppServiceGetPowerStationData                               Endpoint = "/v1/powerStationService/getPowerStationData"
	AppServiceGetPowerStationForHousehold                       Endpoint = "/v1/powerStationService/getPowerStationForHousehold"
	AppServiceGetPowerStationInfo                               Endpoint = "/v1/powerStationService/getPowerStationInfo"
	AppServiceGetPowerStationPR                                 Endpoint = "/v1/powerStationService/getPowerStationPR"
	AppServiceGetPowerStationTableDataSql                       Endpoint = "/v1/devService/getPowerStationTableDataSql"
	AppServiceGetPowerStationTableDataSqlCount                  Endpoint = "/v1/devService/getPowerStationTableDataSqlCount"
	AppServiceGetPowerStatistics                                Endpoint = "/v1/powerStationService/getPowerStatistics"
	AppServiceGetPowerTrendDayData                              Endpoint = "/v1/powerStationService/getPowerTrendDayData"
	AppServiceGetPrivateCloudValidityPeriod                     Endpoint = "/v1/commonService/getPrivateCloudValidityPeriod"
	AppServiceGetProvInfoListByNationCode                       Endpoint = "/v1/commonService/getProvInfoListByNationCode"
	AppServiceGetPsAuthKey                                      Endpoint = "/v1/powerStationService/getPsAuthKey"
	AppServiceGetPsCurveInfo                                    Endpoint = "/v1/devService/getPsCurveInfo"
	AppServiceGetPsDataSupplementTaskList                       Endpoint = "/v1/powerStationService/getPsDataSupplementTaskList"
	AppServiceGetPsDetail                                       Endpoint = "/v1/powerStationService/getPsDetail"
	AppServiceGetPsDetailByUserTokens                           Endpoint = "/v1/powerStationService/getPsDetailByUserTokens"
	AppServiceGetPsDetailForSinglePage                          Endpoint = "/v1/powerStationService/getPsDetailForSinglePage"
	AppServiceGetPsDetailWithPsType                             Endpoint = "/v1/powerStationService/getPsDetailWithPsType"
	AppServiceGetPsHealthState                                  Endpoint = "/v1/powerStationService/getPsHealthState"
	AppServiceGetPsInstallerByPsId                              Endpoint = "/v1/orgService/getPsInstallerByPsId"
	AppServiceGetPsInstallerOrgInfoByPsId                       Endpoint = "/v1/powerStationService/getPsInstallerOrgInfoByPsId"
	AppServiceGetPsList                                         Endpoint = "/v1/powerStationService/getPsList"
	AppServiceGetPsListByName                                   Endpoint = "/v1/powerStationService/getPsListByName"
	AppServiceGetPsListForPsDataByPsId                          Endpoint = "/v1/powerStationService/getPsListForPsDataByPsId"
	AppServiceGetPsListStaticData                               Endpoint = "/v1/powerStationService/getPsListStaticData"
	AppServiceGetPsReport                                       Endpoint = "/v1/reportService/getPsReport"
	AppServiceGetPsUser                                         Endpoint = "/v1/userService/getPsUser"
	AppServiceGetPsWeatherList                                  Endpoint = "/v1/powerStationService/getPsWeatherList"
	AppServiceGetRechargeOrderDetail                            Endpoint = "/onlinepay/getRechargeOrderDetail"
	AppServiceGetRechargeOrderItemDeviceList                    Endpoint = "/onlinepay/getRechargeOrderItemDeviceList"
	AppServiceGetRechargeOrderList                              Endpoint = "/onlinepay/getRechargeOrderList"
	AppServiceGetRegionalTree                                   Endpoint = "/v1/orgService/getRegionalTree"
	AppServiceGetRemoteParamSettingList                         Endpoint = "/v1/devService/getRemoteParamSettingList"
	AppServiceGetRemoteUpgradeDeviceList                        Endpoint = "/v1/devService/getRemoteUpgradeDeviceList"
	AppServiceGetRemoteUpgradeScheduleDetails                   Endpoint = "/v1/devService/getRemoteUpgradeScheduleDetails"
	AppServiceGetRemoteUpgradeSubTasksList                      Endpoint = "/v1/devService/getRemoteUpgradeSubTasksList"
	AppServiceGetRemoteUpgradeTaskList                          Endpoint = "/v1/devService/getRemoteUpgradeTaskList"
	AppServiceGetReportData                                     Endpoint = "/v1/powerStationService/getReportData"
	AppServiceGetReportEmailConfigInfo                          Endpoint = "/v1/reportService/getReportEmailConfigInfo"
	AppServiceGetReportExportColumns                            Endpoint = "/v1/reportService/getReportExportColumns"
	AppServiceGetReportListByUserId                             Endpoint = "/v1/reportService/getReportListByUserId"
	AppServiceGetRobotDynamicCleaningView                       Endpoint = "/v1/devService/getRobotDynamicCleaningView"
	AppServiceGetRobotNumAndSweepCapacity                       Endpoint = "/v1/devService/getRobotNumAndSweepCapacity"
	AppServiceGetRuleUnit                                       Endpoint = "/v1/powerStationService/getRuleUnit"
	AppServiceGetSendReportConfigCron                           Endpoint = "/v1/reportService/getSendReportConfigCron"
	AppServiceGetSerialNum                                      Endpoint = "/v1/devService/getSerialNum"
	AppServiceGetShieldMapConditionList                         Endpoint = "/v1/commonService/getShieldMapConditionList"
	AppServiceGetSimIdBySnList                                  Endpoint = "/v1/devService/getSimIdBySnList"
	AppServiceGetSingleIVData                                   Endpoint = "/v1/devService/getSingleIVData"
	AppServiceGetSnChangeRecord                                 Endpoint = "/v1/devService/getSnChangeRecord"
	AppServiceGetSnConnectionInfo                               Endpoint = "/v1/commonService/getSnConnectionInfo"
	AppServiceGetStationInfoSql                                 Endpoint = "/v1/devService/getStationInfoSql"
	AppServiceGetSungwsConfigCache                              Endpoint = "/v1/commonService/getSungwsConfigCache"
	AppServiceGetSungwsGlobalConfigCache                        Endpoint = "/v1/commonService/getSungwsGlobalConfigCache"
	AppServiceGetSweepDevParamSetTemplate                       Endpoint = "/v1/devService/getSweepDevParamSetTemplate"
	AppServiceGetSweepRobotDevList                              Endpoint = "/v1/devService/getSweepRobotDevList"
	AppServiceGetSysMsg                                         Endpoint = "/v1/otherService/getSysMsg"
	AppServiceGetSysOrgNewList                                  Endpoint = "/v1/otherService/getSysOrgNewList"
	AppServiceGetSysOrgNewOne                                   Endpoint = "/v1/otherService/getSysOrgNewOne"
	AppServiceGetSysUserById                                    Endpoint = "/v1/userService/getSysUserById"
	AppServiceGetTableDataSql                                   Endpoint = "/v1/devService/getTableDataSql"
	AppServiceGetTableDataSqlCount                              Endpoint = "/v1/devService/getTableDataSqlCount"
	AppServiceGetTemplateByInfoType                             Endpoint = "/v1/messageService/getTemplateByInfoType"
	AppServiceGetTemplateList                                   Endpoint = "/v1/devService/getTemplateList"
	AppServiceGetUUIDByUpuuid                                   Endpoint = "/v1/devService/getUUIDByUpuuid"
	AppServiceGetUpTimePoint                                    Endpoint = "/v1/devService/getUpTimePoint"
	AppServiceGetUserById                                       Endpoint = "/v1/userService/getUserById"
	AppServiceGetUserByInstaller                                Endpoint = "/v1/userService/getUserByInstaller"
	AppServiceGetUserDevOnlineOffineCount                       Endpoint = "/v1/devService/getUserDevOnlineOffineCount"
	AppServiceGetUserGDPRAttrs                                  Endpoint = "/v1/userService/getUserGDPRAttrs"
	AppServiceGetUserHavePowerStationCount                      Endpoint = "/v1/userService/getUserHavePowerStationCount"
	AppServiceGetUserInfoByUserAccounts                         Endpoint = "/v1/userService/getUserInfoByUserAccounts"
	AppServiceGetUserList                                       Endpoint = "/v1/userService/getUserList"
	AppServiceGetUserPsOrderList                                Endpoint = "/v1/faultService/getUserPsOrderList"
	AppServiceGetValFromHBase                                   Endpoint = "/v1/commonService/getValFromHBase"
	AppServiceGetValidateCode                                   Endpoint = "/v1/userService/getValidateCode"
	AppServiceGetValidateCodeAtRegister                         Endpoint = "/v1/userService/getValidateCodeAtRegister"
	AppServiceGetWeatherInfo                                    Endpoint = "/v1/powerStationService/getWeatherInfo"
	AppServiceGetWechatPushConfig                               Endpoint = "/v1/userService/getWechatPushConfig"
	AppServiceGetWorkInfo                                       Endpoint = "/v1/otherService/getWorkInfo"
	AppServiceGroupStringCheck                                  Endpoint = "/v1/devService/groupStringCheck"
	AppServiceHandleDevByCommunicationSN                        Endpoint = "/devDataHandleService/handleDevByCommunicationSN"
	AppServiceHouseholdResetPassBySN                            Endpoint = "/v1/userService/householdResetPassBySN"
	AppServiceImmediatePayment                                  Endpoint = "/onlinepay/immediatePayment"
	AppServiceImportExcelData                                   Endpoint = "/v1/devService/importExcelData"
	AppServiceIncomeStatistics                                  Endpoint = "/v1/powerStationService/incomeStatistics"
	AppServiceInformPush                                        Endpoint = "/v1/messageService/informPush"
	AppServiceInsertEmgOrgInfo                                  Endpoint = "/v1/otherService/insertEmgOrgInfo"
	AppServiceInsightSynDeviceStructure2Cloud                   Endpoint = "/v1/powerStationService/insightSynDeviceStructure2Cloud"
	AppServiceIntoDataToHbase                                   Endpoint = "/v1/commonService/intoDataToHbase"
	AppServiceIpLocationQuery                                   Endpoint = "/v1/commonService/ipLocationQuery"
	AppServiceIsHave2GSn                                        Endpoint = "/v1/devService/isHave2GSn"
	AppServiceJudgeDevIsHasInitSetTemplate                      Endpoint = "/v1/devService/judgeDevIsHasInitSetTemplate"
	AppServiceJudgeIsSettingMan                                 Endpoint = "/v1/faultService/judgeIsSettingMan"
	AppServiceListOssFiles                                      Endpoint = "/v1/commonService/listOssFiles"
	AppServiceLoadAreaInfo                                      Endpoint = "/v1/commonService/loadAreaInfo"
	AppServiceLoadPowerStation                                  Endpoint = "/v1/powerStationService/loadPowerStation"
	AppServiceLogin                                             Endpoint = "/v1/userService/login"
	AppServiceLoginByToken                                      Endpoint = "/v1/userService/loginByToken"
	AppServiceLogout                                            Endpoint = "/v1/userService/logout"
	AppServiceMobilePhoneHasBound                               Endpoint = "/v1/userService/mobilePhoneHasBound"
	AppServiceModifiedDeviceInfo                                Endpoint = "/v1/devService/modifiedDeviceInfo"
	AppServiceModifyEmgOrgStruc                                 Endpoint = "/v1/otherService/modifyEmgOrgStruc"
	AppServiceModifyFaultPlan                                   Endpoint = "/v1/faultService/modifyFaultPlan"
	AppServiceModifyOnDutyInfo                                  Endpoint = "/v1/otherService/modifyOnDutyInfo"
	AppServiceModifyPassword                                    Endpoint = "/v1/userService/modifyPassword"
	AppServiceModifyPersonalUnitList                            Endpoint = "/v1/userService/modifyPersonalUnitList"
	AppServiceModifyPsUser                                      Endpoint = "/v1/userService/modifyPsUser"
	AppServiceModuleLogParamSet                                 Endpoint = "/integrationService/moduleLogParamSet"
	AppServiceOperateOssFile                                    Endpoint = "/v1/commonService/operateOssFile"
	AppServiceOperationPowerRobotSweepStrategy                  Endpoint = "/v1/devService/operationPowerRobotSweepStrategy"
	AppServiceOrgPowerReport                                    Endpoint = "/v1/orgService/orgPowerReport"
	AppServiceParamSetTryAgain                                  Endpoint = "/v1/devService/paramSetTryAgain"
	AppServiceParamSetting                                      Endpoint = "/v1/devService/paramSetting"
	AppServicePlanPower                                         Endpoint = "/v1/powerStationService/planPower"
	AppServicePowerDevicePointList                              Endpoint = "/v1/reportService/powerDevicePointList"
	AppServicePowerTrendChartData                               Endpoint = "/v1/powerStationService/powerTrendChartData"
	AppServicePsForcastInfo                                     Endpoint = "/v1/powerStationService/psForcastInfo"
	AppServicePsHourPointsValue                                 Endpoint = "/v1/powerStationService/psHourPointsValue"
	AppServiceQueryAllPsIdAndName                               Endpoint = "/v1/powerStationService/queryAllPsIdAndName"
	AppServiceQueryBatchCreatePsTaskList                        Endpoint = "/v1/powerStationService/queryBatchCreatePsTaskList"
	AppServiceQueryBatchSpeedyAddPowerStationResult             Endpoint = "/v1/powerStationService/queryBatchSpeedyAddPowerStationResult"
	AppServiceQueryCardStatusCTCC                               Endpoint = "/v1/devService/queryCardStatusCTCC"
	AppServiceQueryChildAccountList                             Endpoint = "/v1/userService/queryChildAccountList"
	AppServiceQueryCompensationRecordData                       Endpoint = "/v1/powerStationService/queryCompensationRecordData"
	AppServiceQueryCompensationRecordList                       Endpoint = "/v1/powerStationService/queryCompensationRecordList"
	AppServiceQueryComponent                                    Endpoint = "/v1/devService/queryComponent"
	AppServiceQueryComponentTechnicalParam                      Endpoint = "/v1/devService/queryComponentTechnicalParam"
	AppServiceQueryCountryGridAndRelation                       Endpoint = "/v1/devService/queryCountryGridAndRelation"
	AppServiceQueryCountryList                                  Endpoint = "/v1/commonService/queryCountryList"
	AppServiceQueryCtrlTaskById                                 Endpoint = "/v1/devService/queryCtrlTaskById"
	AppServiceQueryDeviceInfo                                   Endpoint = "/v1/devService/queryDeviceInfo"
	AppServiceQueryDeviceInfoForApp                             Endpoint = "/v1/devService/queryDeviceInfoForApp"
	AppServiceQueryDeviceList                                   Endpoint = "/v1/devService/queryDeviceList"
	AppServiceQueryDeviceListByUserId                           Endpoint = "/v1/devService/queryDeviceListByUserId"
	AppServiceQueryDeviceListForApp                             Endpoint = "/v1/devService/queryDeviceListForApp"
	AppServiceQueryDeviceModelTechnical                         Endpoint = "/v1/devService/queryDeviceModelTechnical"
	AppServiceQueryDevicePointDayMonthYearDataList              Endpoint = "/v1/commonService/queryDevicePointDayMonthYearDataList"
	AppServiceQueryDevicePointMinuteDataList                    Endpoint = "/v1/commonService/queryDevicePointMinuteDataList"
	AppServiceQueryDevicePointsDayMonthYearDataList             Endpoint = "/v1/commonService/queryDevicePointsDayMonthYearDataList"
	AppServiceQueryDeviceRealTimeDataByPsKeys                   Endpoint = "/v1/devService/queryDeviceRealTimeDataByPsKeys"
	AppServiceQueryDeviceRepairList                             Endpoint = "/v1/devService/queryDeviceRepairList"
	AppServiceQueryDeviceTypeInfoList                           Endpoint = "/v1/devService/queryDeviceTypeInfoList"
	AppServiceQueryEnvironmentList                              Endpoint = "/v1/devService/queryEnvironmentList"
	AppServiceQueryFaultList                                    Endpoint = "/v1/faultService/queryFaultList"
	AppServiceQueryFaultPlanDetail                              Endpoint = "/v1/faultService/queryFaultPlanDetail"
	AppServiceQueryFaultRepairSteps                             Endpoint = "/v1/faultService/queryFaultRepairSteps"
	AppServiceQueryFaultTypeAndLevelByCode                      Endpoint = "/v1/faultService/queryFaultTypeAndLevelByCode"
	AppServiceQueryFaultTypeByDevice                            Endpoint = "/v1/faultService/queryFaultTypeByDevice"
	AppServiceQueryFaultTypeByDevicePage                        Endpoint = "/v1/faultService/queryFaultTypeByDevicePage"
	AppServiceQueryFirmwareFilesPage                            Endpoint = "/v1/commonService/queryFirmwareFilesPage"
	AppServiceQueryInfotoAlert                                  Endpoint = "/v1/devService/queryInfotoAlert"
	AppServiceQueryInverterModelList                            Endpoint = "/v1/devService/queryInverterModelList"
	AppServiceQueryInverterVersionList                          Endpoint = "/v1/devService/queryInverterVersionList"
	AppServiceQueryM2MCardInfoCMCC                              Endpoint = "/v1/devService/queryM2MCardInfoCMCC"
	AppServiceQueryM2MCardTermInfoCMCC                          Endpoint = "/v1/devService/queryM2MCardTermInfoCMCC"
	AppServiceQueryModelInfoByModelId                           Endpoint = "/v1/devService/queryModelInfoByModelId"
	AppServiceQueryMutiPointDataList                            Endpoint = "/v1/commonService/queryMutiPointDataList"
	AppServiceQueryNoticeList                                   Endpoint = "/v1/otherService/queryNoticeList"
	AppServiceQueryNumberOfRenewalReminders                     Endpoint = "/v1/devService/queryNumberOfRenewalReminders"
	AppServiceQueryOperRules                                    Endpoint = "/v1/faultService/queryOperRules"
	AppServiceQueryOrderList                                    Endpoint = "/v1/faultService/queryOrderList"
	AppServiceQueryOrderStep                                    Endpoint = "/v1/faultService/queryOrderStep"
	AppServiceQueryOrgGenerationReport                          Endpoint = "/v1/orgService/queryOrgGenerationReport"
	AppServiceQueryOrgInfoList                                  Endpoint = "/v1/userService/queryOrgInfoList"
	AppServiceQueryOrgPowerElecPercent                          Endpoint = "/v1/orgService/queryOrgPowerElecPercent"
	AppServiceQueryOrgPsCompensationRecordList                  Endpoint = "/v1/powerStationService/queryOrgPsCompensationRecordList"
	AppServiceQueryParamSettingTask                             Endpoint = "/v1/devService/queryParamSettingTask"
	AppServiceQueryPersonalUnitList                             Endpoint = "/v1/userService/queryPersonalUnitList"
	AppServiceQueryPointDataTopOne                              Endpoint = "/v1/devService/queryPointDataTopOne"
	AppServiceQueryPowerStationInfo                             Endpoint = "/v1/powerStationService/queryPowerStationInfo"
	AppServiceQueryPsAreaByUserIdAndAreaCode                    Endpoint = "/v1/powerStationService/queryPsAreaByUserIdAndAreaCode"
	AppServiceQueryPsCompensationRecordList                     Endpoint = "/v1/powerStationService/queryPsCompensationRecordList"
	AppServiceQueryPsDataByDate                                 Endpoint = "/v1/powerStationService/queryPsDataByDate"
	AppServiceQueryPsIdList                                     Endpoint = "/v1/powerStationService/queryPsIdList"
	AppServiceQueryPsListByUserIdAndAreaCode                    Endpoint = "/v1/powerStationService/queryPsListByUserIdAndAreaCode"
	AppServiceQueryPsNameByPsId                                 Endpoint = "/v1/devService/queryPsNameByPsId"
	AppServiceQueryPsPrByDate                                   Endpoint = "/v1/powerStationService/queryPsPrByDate"
	AppServiceQueryPsProfit                                     Endpoint = "/v1/powerStationService/queryPsProfit"
	AppServiceQueryPsReportComparativeAnalysisOfPowerGeneration Endpoint = "/v1/powerStationService/queryPsReportComparativeAnalysisOfPowerGeneration"
	AppServiceQueryPsStructureList                              Endpoint = "/v1/devService/queryPsStructureList"
	AppServiceQueryPuuidsByCommandTotalId                       Endpoint = "/v1/devService/queryPuuidsByCommandTotalId"
	AppServiceQueryPuuidsByCommandTotalId2                      Endpoint = "/v1/devService/queryPuuidsByCommandTotalId2"
	AppServiceQueryRepairRuleList                               Endpoint = "/v1/devService/queryRepairRuleList"
	AppServiceQueryReportListForManagementPage                  Endpoint = "/v1/reportService/queryReportListForManagementPage"
	AppServiceQueryReportMsg                                    Endpoint = "/v1/reportService/queryReportMsg"
	AppServiceQuerySharingPs                                    Endpoint = "/v1/powerStationService/querySharingPs"
	AppServiceQuerySysAdvancedParam                             Endpoint = "/v1/devService/querySysAdvancedParam"
	AppServiceQueryTimeBySN                                     Endpoint = "/v1/devService/queryTimeBySN"
	AppServiceQueryTrafficByDateCTCC                            Endpoint = "/v1/devService/queryTrafficByDateCTCC"
	AppServiceQueryTrafficCTCC                                  Endpoint = "/v1/devService/queryTrafficCTCC"
	AppServiceQueryUnitList                                     Endpoint = "/v1/userService/queryUnitList"
	AppServiceQueryUnitUuidBytotalId                            Endpoint = "/v1/devService/queryUnitUuidBytotalId"
	AppServiceQueryUserBtnPri                                   Endpoint = "/v1/userService/queryUserBtnPri"
	AppServiceQueryUserByUserIds                                Endpoint = "/v1/userService/queryUserByUserIds"
	AppServiceQueryUserExtensionAttribute                       Endpoint = "/v1/userService/queryUserExtensionAttribute"
	AppServiceQueryUserForStep                                  Endpoint = "/v1/userService/queryUserForStep"
	AppServiceQueryUserList                                     Endpoint = "/v1/userService/queryUserList"
	AppServiceQueryUserProcessPri                               Endpoint = "/v1/userService/queryUserProcessPri"
	AppServiceQueryUserWechatBindRel                            Endpoint = "/v1/userService/queryUserWechatBindRel"
	AppServiceQueryUuidByTotalIdAndUuid                         Endpoint = "/v1/devService/queryUuidByTotalIdAndUuid"
	AppServiceRechargeOrderSetMeal                              Endpoint = "/v1/devService/rechargeOrderSetMeal"
	AppServiceRenewSendReportConfirmEmail                       Endpoint = "/v1/reportService/renewSendReportConfirmEmail"
	AppServiceReportList                                        Endpoint = "/v1/powerStationService/reportList"
	AppServiceSaveCustomerEmployee                              Endpoint = "/v1/devService/saveCustomerEmployee"
	AppServiceSaveDevSimList                                    Endpoint = "/v1/devService/saveDevSimList"
	AppServiceSaveDeviceAccountBatchData                        Endpoint = "/v1/devService/saveDeviceAccountBatchData"
	AppServiceSaveEnviromentIncomeInfos                         Endpoint = "/v1/powerStationService/saveEnviromentIncomeInfos"
	AppServiceSaveEnvironmentCurve                              Endpoint = "/v1/devService/saveEnvironmentCurve"
	AppServiceSaveFirmwareFile                                  Endpoint = "/v1/commonService/saveFirmwareFile"
	AppServiceSaveIncomeSettingInfos                            Endpoint = "/v1/powerStationService/saveIncomeSettingInfos"
	AppServiceSaveOrUpdateGroupStringCheckRule                  Endpoint = "/v1/devService/saveOrUpdateGroupStringCheckRule"
	AppServiceSaveParamModel                                    Endpoint = "/v1/devService/saveParamModel"
	AppServiceSavePowerCharges                                  Endpoint = "/v1/powerStationService/savePowerCharges"
	AppServiceSavePowerDevicePoint                              Endpoint = "/v1/reportService/savePowerDevicePoint"
	AppServiceSavePowerRobotInfo                                Endpoint = "/v1/devService/savePowerRobotInfo"
	AppServiceSavePowerRobotSweepAttr                           Endpoint = "/v1/devService/savePowerRobotSweepAttr"
	AppServiceSavePowerSettingCharges                           Endpoint = "/v1/powerStationService/savePowerSettingCharges"
	AppServiceSavePowerSettingInfo                              Endpoint = "/v1/powerStationService/savePowerSettingInfo"
	AppServiceSaveProductionBatchData                           Endpoint = "/v1/devService/saveProductionBatchData"
	AppServiceSaveRechargeOrderObj                              Endpoint = "/onlinepay/saveRechargeOrderObj"
	AppServiceSaveRechargeOrderOtherInfo                        Endpoint = "/onlinepay/saveRechargeOrderOtherInfo"
	AppServiceSaveRepair                                        Endpoint = "/v1/faultService/saveRepair"
	AppServiceSaveReportExportColumns                           Endpoint = "/v1/reportService/saveReportExportColumns"
	AppServiceSaveSetParam                                      Endpoint = "/v1/devService/saveSetParam"
	AppServiceSaveSysUserMsg                                    Endpoint = "/v1/otherService/saveSysUserMsg"
	AppServiceSaveTemplate                                      Endpoint = "/v1/devService/saveTemplate"
	AppServiceSearchM2MMonthFlowCMCC                            Endpoint = "/v1/devService/searchM2MMonthFlowCMCC"
	AppServiceSelectSysTranslationNames                         Endpoint = "/v1/reportService/selectSysTranslationNames"
	AppServiceSendPsTimeZoneInstruction                         Endpoint = "/devDataHandleService/sendPsTimeZoneInstruction"
	AppServiceSetUpFormulaFaultAnalyse                          Endpoint = "/v1/powerStationService/setUpFormulaFaultAnalyse"
	AppServiceSetUserGDPRAttrs                                  Endpoint = "/v1/userService/setUserGDPRAttrs"
	AppServiceSettingNotice                                     Endpoint = "/v1/userService/settingNotice"
	AppServiceShareMyPs                                         Endpoint = "/v1/powerStationService/shareMyPs"
	AppServiceSharePsBySN                                       Endpoint = "/v1/powerStationService/sharePsBySN"
	AppServiceShowInverterByUnit                                Endpoint = "/v1/devService/showInverterByUnit"
	AppServiceShowOnlineUsers                                   Endpoint = "/v1/userService/showOnlineUsers"
	AppServiceShowWarning                                       Endpoint = "/v1/userService/showWarning"
	AppServiceSnIsExist                                         Endpoint = "/v1/devService/snIsExist"
	AppServiceSnsIsExist                                        Endpoint = "/v1/devService/snsIsExist"
	AppServiceSpeedyAddPowerStation                             Endpoint = "/v1/powerStationService/speedyAddPowerStation"
	AppServiceStationDeviceHistoryDataList                      Endpoint = "/v1/powerStationService/stationDeviceHistoryDataList"
	AppServiceStationUnitsList                                  Endpoint = "/v1/powerStationService/stationUnitsList"
	AppServiceStationsDiscreteData                              Endpoint = "/v1/devService/stationsDiscreteData"
	AppServiceStationsIncomeList                                Endpoint = "/v1/powerStationService/stationsIncomeList"
	AppServiceStationsPointReport                               Endpoint = "/v1/powerStationService/stationsPointReport"
	AppServiceStationsYearPlanReport                            Endpoint = "/v1/reportService/stationsYearPlanReport"
	AppServiceSureAndImportSelettlementData                     Endpoint = "/v1/otherService/sureAndImportSelettlementData"
	AppServiceSweepDevParamSet                                  Endpoint = "/v1/devService/sweepDevParamSet"
	AppServiceSweepDevRunControl                                Endpoint = "/v1/devService/sweepDevRunControl"
	AppServiceSweepDevStrategyIssue                             Endpoint = "/v1/devService/sweepDevStrategyIssue"
	AppServiceSysTimeZoneList                                   Endpoint = "/v1/commonService/sysTimeZoneList"
	AppServiceUnLockUser                                        Endpoint = "/v1/userService/unLockUser"
	AppServiceUnlockChildAccount                                Endpoint = "/v1/userService/unlockChildAccount"
	AppServiceUpdateCommunicationModuleState                    Endpoint = "/v1/devService/updateCommunicationModuleState"
	AppServiceUpdateDevInstalledPower                           Endpoint = "/v1/devService/updateDevInstalledPower"
	AppServiceUpdateFault                                       Endpoint = "/v1/faultService/updateFaultStatus"
	AppServiceUpdateFaultData                                   Endpoint = "/v1/faultService/updateFaultData"
	AppServiceUpdateFaultMsgByFaultCode                         Endpoint = "/v1/faultService/updateFaultMsgByFaultCode"
	AppServiceUpdateFaultStatus                                 Endpoint = "/v1/faultService/updateFaultStatus"
	AppServiceUpdateHouseholdWorkOrder                          Endpoint = "/v1/faultService/updateHouseholdWorkOrder"
	AppServiceUpdateInverterSn2ModuleSn                         Endpoint = "/devDataHandleService/updateInverterSn2ModuleSn"
	AppServiceUpdateOperateTicketAttachmentId                   Endpoint = "/v1/faultService/updateOperateTicketAttachmentId"
	AppServiceUpdateOrderDeviceByCustomerService                Endpoint = "/onlinepay/updateOrderDeviceByCustomerService"
	AppServiceUpdateOwnerFaultConfig                            Endpoint = "/v1/faultService/updateOwnerFaultConfig"
	AppServiceUpdateParamSettingSysMsg                          Endpoint = "/v1/devService/updateParamSettingSysMsg"
	AppServiceUpdatePlatformLevelFaultLevel                     Endpoint = "/v1/faultService/updatePlatformLevelFaultLevel"
	AppServiceUpdatePowerDevicePoint                            Endpoint = "/v1/reportService/updatePowerDevicePoint"
	AppServiceUpdatePowerRobotInfo                              Endpoint = "/v1/devService/updatePowerRobotInfo"
	AppServiceUpdatePowerRobotSweepAttr                         Endpoint = "/v1/devService/updatePowerRobotSweepAttr"
	AppServiceUpdatePowerStationForHousehold                    Endpoint = "/v1/powerStationService/updatePowerStationForHousehold"
	AppServiceUpdatePowerStationInfo                            Endpoint = "/v1/powerStationService/updatePowerStationInfo"
	AppServiceUpdatePowerUserInfo                               Endpoint = "/v1/userService/updatePowerUserInfo"
	AppServiceUpdateReportConfigByEmailAddr                     Endpoint = "/v1/reportService/updateReportConfigByEmailAddr"
	AppServiceUpdateShareAttr                                   Endpoint = "/v1/powerStationService/updateShareAttr"
	AppServiceUpdateSnIsSureFlag                                Endpoint = "/devDataHandleService/updateSnIsSureFlag"
	AppServiceUpdateStationPics                                 Endpoint = "/v1/powerStationService/updateStationPics"
	AppServiceUpdateSysAdvancedParam                            Endpoint = "/v1/devService/updateSysAdvancedParam"
	AppServiceUpdateSysOrgNew                                   Endpoint = "/v1/otherService/updateSysOrgNew"
	AppServiceUpdateTemplate                                    Endpoint = "/v1/devService/updateDataCurveTemplate"
	AppServiceUpdateUinfoNetEaseUser                            Endpoint = "/v1/userService/updateUinfoNetEaseUser"
	AppServiceUpdateUserExtensionAttribute                      Endpoint = "/v1/userService/updateUserExtensionAttribute"
	AppServiceUpdateUserLanguage                                Endpoint = "/v1/userService/updateUserLanguage"
	AppServiceUpdateUserPosition                                Endpoint = "/v1/userService/updateUserPosition"
	AppServiceUpdateUserUpOrg                                   Endpoint = "/v1/orgService/updateUserUpOrg"
	AppServiceUpgrade                                           Endpoint = "/v1/userService/upgrade"
	AppServiceUpgrate                                           Endpoint = "/v1/userService/upgrade"
	AppServiceUploadFileToOss                                   Endpoint = "/v1/commonService/uploadFileToOss"
	AppServiceUserAgreeGdprProtocol                             Endpoint = "/v1/userService/userAgreeGdprProtocol"
	AppServiceUserInfoUniqueCheck                               Endpoint = "/v1/userService/userInfoUniqueCheck"
	AppServiceUserMailHasBound                                  Endpoint = "/v1/userService/userMailHasBound"
	AppServiceUserRegister                                      Endpoint = "/v1/userService/userRegister"
	MailServiceSendMail                                         Endpoint = "/v1/messageService/sendMail"
	MailServiceSendMailByTemplate                               Endpoint = "/v1/messageService/sendMailByTemplate"
	MapServiceCoordinateTransformat                             Endpoint = "/v1/commonService/coordinateTransformat"
	MsgServiceDealMsgReceive                                    Endpoint = "/v1/messageService/dealMsgReceive"
	MsgServicePushNoticeMsg                                     Endpoint = "/v1/messageService/pushNoticeMsg"
	MsgServiceSendMsg                                           Endpoint = "/v1/messageService/sendMsg"
	MttvScreenServiceAccumEnergyPsKpiData                       Endpoint = "/v1/powerStationService/accumEnergyPsKpiData"
	MttvScreenServiceAddBuildProgressing                        Endpoint = "/v1/powerStationService/addBuildProgressing"
	MttvScreenServiceDeleteBuildProgressing                     Endpoint = "/v1/powerStationService/deleteBuildProgressing"
	MttvScreenServiceEnergyEquivalentHoursRanking               Endpoint = "/v1/powerStationService/energyEquivalentHoursRanking"
	MttvScreenServiceEnergyGetRankBySortName                    Endpoint = "/v1/powerStationService/energyGetRankBySortName"
	MttvScreenServiceEnergyPovertyAlleviation                   Endpoint = "/v1/orgService/energyPovertyAlleviation"
	MttvScreenServiceEnergyPowerGenerationTrends                Endpoint = "/v1/orgService/energyPowerGenerationTrends"
	MttvScreenServiceFindSingleStationPR                        Endpoint = "/v1/powerStationService/findSingleStationPR"
	MttvScreenServiceGetCapabilityTrend                         Endpoint = "/v1/powerStationService/getCapabilityTrend"
	MttvScreenServiceGetKpiByUserIdAndAreaCode                  Endpoint = "/v1/powerStationService/getKpiByUserIdAndAreaCode"
	MttvScreenServiceGetMapByUser                               Endpoint = "/v1/powerStationService/getMapByUser"
	MttvScreenServiceGetOrgProByUserId                          Endpoint = "/v1/orgService/getOrgProByUserId"
	MttvScreenServiceGetPlanAndActualPower                      Endpoint = "/v1/powerStationService/getPlanAndActualPower"
	MttvScreenServiceGetPsDeviceListValue                       Endpoint = "/v1/powerStationService/getPsDeviceListValue"
	MttvScreenServiceGetPsInfoWithJoinGridByPsId                Endpoint = "/v1/powerStationService/getPsInfoWithJoinGridByPsId"
	MttvScreenServiceGetPsKpiForHoursByPsId                     Endpoint = "/v1/powerStationService/getPsKpiForHoursByPsId"
	MttvScreenServiceGetPsListByMapId                           Endpoint = "/v1/powerStationService/getPsListByMapId"
	MttvScreenServiceGetPsListByUserIdAndAreaCode               Endpoint = "/v1/powerStationService/getPsListByUserIdAndAreaCode"
	MttvScreenServiceGetTheoryAndActualPower                    Endpoint = "/v1/powerStationService/getTheoryAndActualPower"
	MttvScreenServiceNextLevelOrgList                           Endpoint = "/v1/orgService/nextLevelOrgList"
	MttvScreenServiceNextLevelOrgStatisticalDataList            Endpoint = "/v1/orgService/nextLevelOrgStatisticalDataList"
	MttvScreenServiceOrgPowerReport                             Endpoint = "/v1/orgService/orgPowerReport"
	MttvScreenServiceQueryBuildProgressing                      Endpoint = "/v1/powerStationService/queryBuildProgressing"
	MttvScreenServiceQueryBuildProgressingNew                   Endpoint = "/v1/powerStationService/queryBuildProgressingNew"
	MttvScreenServiceQueryBuildProgressingOne                   Endpoint = "/v1/powerStationService/queryBuildProgressingOne"
	MttvScreenServiceQueryNearlyTwoYearsGenAndPrft              Endpoint = "/v1/orgService/queryNearlyTwoYearsGenAndPrft"
	MttvScreenServiceQuerySaveEnergyPsSOH                       Endpoint = "/v1/powerStationService/querySaveEnergyPsSOH"
	MttvScreenServiceQueryScreenUserMdIfo                       Endpoint = "/v1/userService/queryScreenUserMdIfo"
	MttvScreenServiceSaveOrUpdatePosition                       Endpoint = "/v1/devService/saveOrUpdatePosition"
	MttvScreenServiceUpdateBuildProgressing                     Endpoint = "/v1/powerStationService/updateBuildProgressing"
	PowerPointServiceQueryPointDataTopOne                       Endpoint = "/v1/devService/queryPointDataTopOne"
	WebAppServiceAddMaterial                                    Endpoint = "/v1/otherService/addMaterial"
	WebAppServiceAddOptTicketInfo                               Endpoint = "/v1/faultService/addOptTicketInfo"
	WebAppServiceAddSpareParts                                  Endpoint = "/v1/otherService/addSpareParts"
	WebAppServiceAssociateQueryFaultNames                       Endpoint = "/v1/faultService/associateQueryFaultNames"
	WebAppServiceAuditPsDeviceCheck                             Endpoint = "/v1/devService/auditPsDeviceCheck"
	WebAppServiceCalcOutputRankByDay                            Endpoint = "/v1/powerStationService/calcOutputRankByDay"
	WebAppServiceChangeReadStatus                               Endpoint = "/v1/reportService/changeReadStatus"
	WebAppServiceCheckMaterialName                              Endpoint = "/v1/otherService/checkMaterialName"
	WebAppServiceConfirmFault                                   Endpoint = "/v1/faultService/confirmOrCloseFault"
	WebAppServiceCopeOperateTicket                              Endpoint = "/v1/faultService/copeOperateTicket"
	WebAppServiceCopySecondTypeTicket                           Endpoint = "/v1/faultService/copySecondTypeTicket"
	WebAppServiceCopyWorkTicket                                 Endpoint = "/v1/faultService/copyWorkTicket"
	WebAppServiceDelOptTicketInfo                               Endpoint = "/v1/faultService/delOptTicketInfo"
	WebAppServiceDeleteDuty                                     Endpoint = "/v1/otherService/deleteDuty"
	WebAppServiceDeleteDutyMid                                  Endpoint = "/v1/otherService/deleteDutyMid"
	WebAppServiceDeleteMaterial                                 Endpoint = "/v1/otherService/deleteMaterial"
	WebAppServiceDeleteOrSharedSelfReport                       Endpoint = "/v1/reportService/deleteOrSharedSelfReport"
	WebAppServiceDeleteSecondTypeTicket                         Endpoint = "/v1/faultService/deleteSecondTypeTicket"
	WebAppServiceDeleteSparePartsById                           Endpoint = "/v1/otherService/deleteSparePartsById"
	WebAppServiceDeleteWorkTicket                               Endpoint = "/v1/faultService/deleteWorkTicket"
	WebAppServiceDeviceFactoryList                              Endpoint = "/v1/devService/deviceFactoryList"
	WebAppServiceDispartDataPageList                            Endpoint = "/v1/commonService/dispartDataPageList"
	WebAppServiceExecuteTask                                    Endpoint = "/v1/faultService/executeTask"
	WebAppServiceFindCurrentTask                                Endpoint = "/v1/faultService/findCurrentTask"
	WebAppServiceFindDeviceMessageByPskey                       Endpoint = "/v1/devService/findDeviceMessageByPskey"
	WebAppServiceFindFactoryMessage                             Endpoint = "/v1/devService/findFactoryMessage"
	WebAppServiceFindImgResources                               Endpoint = "/v1/faultService/findImgResources"
	WebAppServiceFindMateiralSubType                            Endpoint = "/v1/otherService/findMateiralSubType"
	WebAppServiceFindMaterialById                               Endpoint = "/v1/otherService/findMaterialById"
	WebAppServiceFindMyDealedCurrentTask                        Endpoint = "/v1/faultService/findMyDealedCurrentTask"
	WebAppServiceFindMyDealedImgResources                       Endpoint = "/v1/faultService/findMyDealedImgResources"
	WebAppServiceFindSeriesInverterData                         Endpoint = "/v1/devService/findSeriesInverterData"
	WebAppServiceFindWebRole                                    Endpoint = "/v1/userService/findWebRole"
	WebAppServiceGetAllPsFaultCount                             Endpoint = "/v1/faultService/getAllPsFaultCount"
	WebAppServiceGetAllPsFaultCountByUserId                     Endpoint = "/v1/faultService/getAllPsFaultCountByUserId"
	WebAppServiceGetAllPsList                                   Endpoint = "/v1/powerStationService/getAllPsList"
	WebAppServiceGetAllStore                                    Endpoint = "/v1/otherService/getAllStore"
	WebAppServiceGetBaseDeviceInfo                              Endpoint = "/v1/devService/getBaseDeviceInfo"
	WebAppServiceGetBoxData                                     Endpoint = "/v1/devService/getBoxData"
	WebAppServiceGetCBoxTree                                    Endpoint = "/v1/devService/getCBoxTree"
	WebAppServiceGetCheckDevTypeList                            Endpoint = "/v1/devService/getCheckDevTypeList"
	WebAppServiceGetCheckUserList                               Endpoint = "/v1/userService/getCheckUserList"
	WebAppServiceGetChildOrg                                    Endpoint = "/v1/otherService/getChildOrg"
	WebAppServiceGetCo                                          Endpoint = "/v1/powerStationService/getCo"
	WebAppServiceGetCodeTreeMap                                 Endpoint = "/v1/commonService/getCodeTreeMap"
	WebAppServiceGetDST                                         Endpoint = "/v1/userService/getDST"
	WebAppServiceGetDataCounts                                  Endpoint = "/v1/commonService/getDataCounts"
	WebAppServiceGetDataInfo                                    Endpoint = "/v1/powerStationService/getDataInfo"
	WebAppServiceGetDevList                                     Endpoint = "/v1/devService/getDevList"
	WebAppServiceGetDevName                                     Endpoint = "/v1/devService/getDevName"
	WebAppServiceGetDevTypeList                                 Endpoint = "/v1/devService/getDevTypeList"
	WebAppServiceGetDeviceDataList                              Endpoint = "/v1/reportService/getDeviceDataList"
	WebAppServiceGetDeviceFactory                               Endpoint = "/v1/devService/getDeviceFactory"
	WebAppServiceGetDeviceInfoForCheck                          Endpoint = "/v1/devService/getDeviceInfoForCheck"
	WebAppServiceGetDevicePointAttrs                            Endpoint = "/v1/devService/getDevicePointAttrs"
	WebAppServiceGetDeviceTreeChild                             Endpoint = "/v1/devService/getDeviceTreeChild"
	WebAppServiceGetDeviceUuid                                  Endpoint = "/v1/devService/getDeviceUuid"
	WebAppServiceGetDutyInfoById                                Endpoint = "/v1/otherService/getDutyInfoById"
	WebAppServiceGetDutyOrgZtree                                Endpoint = "/v1/otherService/getDutyOrgZtree"
	WebAppServiceGetElecEffectList                              Endpoint = "/v1/faultService/getElecEffectList"
	WebAppServiceGetEnvironmentInfo                             Endpoint = "/v1/devService/getEnvironmentInfo"
	WebAppServiceGetFaultList                                   Endpoint = "/v1/faultService/getFaultList"
	WebAppServiceGetFaultName                                   Endpoint = "/v1/faultService/getFaultName"
	WebAppServiceGetFaultOrder                                  Endpoint = "/v1/faultService/getFaultOrder"
	WebAppServiceGetFaultOrderByOrderId                         Endpoint = "/v1/faultService/getFaultOrderByOrderId"
	WebAppServiceGetFaultOrderList                              Endpoint = "/v1/faultService/getFaultOrderList"
	WebAppServiceGetFaultOrderStepList                          Endpoint = "/v1/faultService/getFaultOrderStepList"
	WebAppServiceGetHTRoleList                                  Endpoint = "/v1/userService/getHTRoleList"
	WebAppServiceGetHistoryComments                             Endpoint = "/v1/faultService/getHistoryComments"
	WebAppServiceGetInfo                                        Endpoint = "/v1/devService/getInfo"
	WebAppServiceGetInverteTableListCount                       Endpoint = "/v1/devService/getInverteTableListCount"
	WebAppServiceGetInverterDiscreteDistributioList             Endpoint = "/v1/reportService/getInverterDiscreteDistributioList"
	WebAppServiceGetInverterDiscreteList                        Endpoint = "/v1/reportService/getInverterDiscreteList"
	WebAppServiceGetInverterFactoryList                         Endpoint = "/v1/reportService/getInverterFactoryList"
	WebAppServiceGetInverterInfo                                Endpoint = "/v1/devService/getInverterInfo"
	WebAppServiceGetLoadCurveList                               Endpoint = "/v1/reportService/getLoadCurveList"
	WebAppServiceGetMqttConfigInfoByAppkey                      Endpoint = "/v1/commonService/getMqttConfigInfoByAppkey"
	WebAppServiceGetMultiPowers                                 Endpoint = "/v1/devService/getMultiPowers"
	WebAppServiceGetOndutyQuery                                 Endpoint = "/v1/otherService/getOndutyQuery"
	WebAppServiceGetOperateTicketUserList                       Endpoint = "/v1/faultService/getOperateTicketUserList"
	WebAppServiceGetOptTicketsAttachments                       Endpoint = "/v1/faultService/getOptTicketsAttachments"
	WebAppServiceGetOrderCount                                  Endpoint = "/v1/faultService/getOrderCount"
	WebAppServiceGetOrderData                                   Endpoint = "/v1/faultService/getOrderData"
	WebAppServiceGetOrderDataSize                               Endpoint = "/v1/faultService/getOrderDataSize"
	WebAppServiceGetOrgPsEquipmentList                          Endpoint = "/v1/faultService/getOrgPsEquipmentList"
	WebAppServiceGetOrgPsPowerGenerationSummaryReport           Endpoint = "/v1/reportService/getOrgPsPowerGenerationSummaryReport"
	WebAppServiceGetParentUidChain                              Endpoint = "/v1/devService/getParentUidChain"
	WebAppServiceGetPowerKwhkwpList                             Endpoint = "/v1/powerStationService/getPowerKwhkwpList"
	WebAppServiceGetPowerPrList                                 Endpoint = "/v1/powerStationService/getPowerPrList"
	WebAppServiceGetPowerPredictionInfo                         Endpoint = "/v1/reportService/getPowerPredictionInfo"
	WebAppServiceGetPowerTrendDayData                           Endpoint = "/v1/powerStationService/getPowerTrendDayData"
	WebAppServiceGetPowerTrendMonthData                         Endpoint = "/v1/powerStationService/getPowerTrendMonthData"
	WebAppServiceGetPowerTrendYearData                          Endpoint = "/v1/powerStationService/getPowerTrendYearData"
	WebAppServiceGetPowerValue                                  Endpoint = "/v1/reportService/getPowerValue"
	WebAppServiceGetPsBlock                                     Endpoint = "/v1/devService/getPsBlock"
	WebAppServiceGetPsBlockData                                 Endpoint = "/v1/devService/getPsBlockData"
	WebAppServiceGetPsBlockTree                                 Endpoint = "/v1/devService/getPsBlockTree"
	WebAppServiceGetPsBoxListCount                              Endpoint = "/v1/devService/getPsBoxListCount"
	WebAppServiceGetPsCBoxDetail                                Endpoint = "/v1/devService/getPsCBoxDetail"
	WebAppServiceGetPsContact                                   Endpoint = "/v1/powerStationService/getPsContact"
	WebAppServiceGetPsDataVal                                   Endpoint = "/v1/devService/getPsDataVal"
	WebAppServiceGetPsDeviceCheckList                           Endpoint = "/v1/devService/getPsDeviceCheckList"
	WebAppServiceGetPsDeviceFaultList                           Endpoint = "/v1/faultService/getPsDeviceFaultList"
	WebAppServiceGetPsFaultList                                 Endpoint = "/v1/faultService/getPsFaultList"
	WebAppServiceGetPsIdByUserId                                Endpoint = "/v1/powerStationService/getPsIdByUserId"
	WebAppServiceGetPsIdState                                   Endpoint = "/v1/powerStationService/getPsIdState"
	WebAppServiceGetPsList                                      Endpoint = "/v1/powerStationService/getPsListForWeb"
	WebAppServiceGetPsListForWorkTicket                         Endpoint = "/v1/faultService/getPsListForWorkTicket"
	WebAppServiceGetPsPictureMessage                            Endpoint = "/v1/powerStationService/getPsPictureMessage"
	WebAppServiceGetPsTicketSizeAndClockNum                     Endpoint = "/v1/faultService/getPsTicketSizeAndClockNum"
	WebAppServiceGetPsTree                                      Endpoint = "/v1/devService/getPsTree"
	WebAppServiceGetPsTreeChild                                 Endpoint = "/v1/devService/getPsTreeChild"
	WebAppServiceGetPsUserList                                  Endpoint = "/v1/userService/getPsUserList"
	WebAppServiceGetPsValue                                     Endpoint = "/v1/powerStationService/getPsValue"
	WebAppServiceGetPscSeriseData                               Endpoint = "/v1/devService/getPscSeriseData"
	WebAppServiceGetReportInfoByReportId                        Endpoint = "/v1/reportService/getReportInfoByReportId"
	WebAppServiceGetReportListByType                            Endpoint = "/v1/reportService/getReportListByType"
	WebAppServiceGetReportPsTree                                Endpoint = "/v1/reportService/getReportPsTree"
	WebAppServiceGetRoleList                                    Endpoint = "/v1/userService/getRoleList"
	WebAppServiceGetSafeEffectList                              Endpoint = "/v1/faultService/getSafeEffectList"
	WebAppServiceGetSecondTypeTicketList                        Endpoint = "/v1/faultService/getSecondTypeTicketList"
	WebAppServiceGetSecondTypeTicketListForTicketDetail         Endpoint = "/v1/faultService/getSecondTypeTicketListForTicketDetail"
	WebAppServiceGetSelfReportPoint                             Endpoint = "/v1/reportService/getSelfReportPoint"
	WebAppServiceGetSparePartsDetail                            Endpoint = "/v1/otherService/getSparePartsDetail"
	WebAppServiceGetStatementList                               Endpoint = "/v1/reportService/getStatementList"
	WebAppServiceGetStoreByStationId                            Endpoint = "/v1/otherService/getStoreByStationId"
	WebAppServiceGetSysUserList                                 Endpoint = "/v1/userService/getSysUserList"
	WebAppServiceGetTableList                                   Endpoint = "/v1/devService/getTableList"
	WebAppServiceGetUserList                                    Endpoint = "/v1/userService/getUserList"
	WebAppServiceGetWeather                                     Endpoint = "/v1/powerStationService/getWeather"
	WebAppServiceGetWorkTicketList                              Endpoint = "/v1/faultService/getWorkTicketList"
	WebAppServiceGetWorkTicketListForTicketDetail               Endpoint = "/v1/faultService/getWorkTicketListForTicketDetail"
	WebAppServiceGetWorkTicketRunningCount                      Endpoint = "/v1/faultService/getWorkTicketRunningCount"
	WebAppServiceGetWorkTicketUserList                          Endpoint = "/v1/faultService/getWorkTicketUserList"
	WebAppServiceGetinverterType                                Endpoint = "/v1/devService/getinverterType"
	WebAppServiceGetreportPermissionByUser                      Endpoint = "/v1/reportService/getPsIdByUserId"
	WebAppServiceHandleValue                                    Endpoint = "/v1/reportService/handleValue"
	WebAppServiceModifyDeviceInfo                               Endpoint = "/v1/devService/modifyDeviceInfo"
	WebAppServiceOperaStoreSpareParts                           Endpoint = "/v1/otherService/operaStoreSpareParts"
	WebAppServiceOperateBillTransferToUser                      Endpoint = "/v1/faultService/operateBillTransferToUser"
	WebAppServiceQueryAllStockInventory                         Endpoint = "/v1/otherService/queryAllStockInventory"
	WebAppServiceQueryBatteryBoardsList                         Endpoint = "/v1/devService/queryBatteryBoardsList"
	WebAppServiceQueryBatteryBoardsPointsData                   Endpoint = "/v1/devService/queryBatteryBoardsPointsData"
	WebAppServiceQueryCodeByType                                Endpoint = "/v1/commonService/queryCodeByType"
	WebAppServiceQueryDeviceInfoList                            Endpoint = "/v1/devService/queryDeviceInfoList"
	WebAppServiceQueryElectricityCalendarData                   Endpoint = "/v1/reportService/queryElectricityCalendarData"
	WebAppServiceQueryFaultCodes                                Endpoint = "/v1/faultService/queryFaultCodes"
	WebAppServiceQueryFaultLevelAndType                         Endpoint = "/v1/faultService/queryFaultLevelAndType"
	WebAppServiceQueryFaultNames                                Endpoint = "/v1/faultService/queryFaultNames"
	WebAppServiceQueryMaterialType                              Endpoint = "/v1/otherService/queryMaterialType"
	WebAppServiceQueryNounAndKlgList                            Endpoint = "/v1/faultService/queryNounAndKlgList"
	WebAppServiceQueryNounList                                  Endpoint = "/v1/faultService/queryNounList"
	WebAppServiceQueryOptTickctInfo                             Endpoint = "/v1/faultService/queryOptTickctInfo"
	WebAppServiceQueryOrgIdByUser                               Endpoint = "/v1/userService/queryOrgIdByUser"
	WebAppServiceQueryPsCountryList                             Endpoint = "/v1/commonService/queryPsCountryList"
	WebAppServiceQueryPsProvcnList                              Endpoint = "/v1/commonService/queryPsProvcnList"
	WebAppServiceQueryPsTypeByPsId                              Endpoint = "/v1/powerStationService/queryPsTypeByPsId"
	WebAppServiceQuerySparePartsList                            Endpoint = "/v1/otherService/querySparePartsList"
	WebAppServiceQueryStoreList                                 Endpoint = "/v1/otherService/queryStoreList"
	WebAppServiceQuerySysTimezone                               Endpoint = "/v1/commonService/querySysTimezone"
	WebAppServiceQueryUnInventorySpareList                      Endpoint = "/v1/otherService/queryUnInventorySpareList"
	WebAppServiceQueryUserCurveTemplateData                     Endpoint = "/v1/devService/queryUserCurveTemplateData"
	WebAppServiceRenewOperation                                 Endpoint = "/v1/devService/renewOperation"
	WebAppServiceSaveCustomReport                               Endpoint = "/v1/reportService/saveCustomReport"
	WebAppServiceSaveDutyInfo                                   Endpoint = "/v1/otherService/saveDutyInfo"
	WebAppServiceSaveInventory                                  Endpoint = "/v1/otherService/saveInventory"
	WebAppServiceSaveMaterial                                   Endpoint = "/v1/devService/saveMaterial"
	WebAppServiceSaveSecondTypeTicket                           Endpoint = "/v1/faultService/saveSecondTypeTicket"
	WebAppServiceSaveSelfReportPoint                            Endpoint = "/v1/reportService/saveSelfReportPoint"
	WebAppServiceSaveWorkTicket                                 Endpoint = "/v1/faultService/saveWorkTicket"
	WebAppServiceSecondTypeTicketFlowImplementStep              Endpoint = "/v1/faultService/secondTypeTicketFlowImplementStep"
	WebAppServiceSecondTypeTicketFlowTransferStep               Endpoint = "/v1/faultService/secondTypeTicketFlowTransferStep"
	WebAppServiceSecondTypeUpdateSign                           Endpoint = "/v1/faultService/secondTypeUpdateSign"
	WebAppServiceSelectPowerPageList                            Endpoint = "/v1/powerStationService/selectPowerPageList"
	WebAppServiceShowAnalyzefxDetail                            Endpoint = "/v1/reportService/showAnalyzefxDetail"
	WebAppServiceShowFxReport                                   Endpoint = "/v1/reportService/showFxReport"
	WebAppServiceShowMaterNameList                              Endpoint = "/v1/otherService/showMaterNameList"
	WebAppServiceShowMaterSubTypeList                           Endpoint = "/v1/otherService/showMaterSubTypeList"
	WebAppServiceShowPSView                                     Endpoint = "/v1/powerStationService/showPSView"
	WebAppServiceShowTjReport                                   Endpoint = "/v1/reportService/showTjReport"
	WebAppServiceTemplateLikesInfo                              Endpoint = "/v1/faultService/templateLikesInfo"
	WebAppServiceUpdOptTicketInfo                               Endpoint = "/v1/faultService/updOptTicketInfo"
	WebAppServiceUpdataWorkTicketAfterStartProcess              Endpoint = "/v1/faultService/updataWorkTicketAfterStartProcess"
	WebAppServiceUpdateBillTicketForTask                        Endpoint = "/v1/faultService/updateBillTicketForTask"
	WebAppServiceUpdateDutyInfo                                 Endpoint = "/v1/otherService/updateDutyInfo"
	WebAppServiceUpdateKnowledgeBaseUseNumber                   Endpoint = "/v1/faultService/updateKnowledgeBaseUseNumber"
	WebAppServiceUpdateMaterial                                 Endpoint = "/v1/otherService/updateMaterial"
	WebAppServiceUpdateSpareParts                               Endpoint = "/v1/otherService/updateSpareParts"
	WebAppServiceUpdateStopReason                               Endpoint = "/v1/devService/updateStopReason"
	WebAppServiceUpdateTemplate                                 Endpoint = "/v1/faultService/updateKnowledgeBaseCitationCount"
	WebIscmAppServiceAddPowerDeviceModel                        Endpoint = "/v1/devService/getDevSysTypeAndFactoryList"
	WebIscmAppServiceAddPowerPointManage                        Endpoint = "/v1/devService/addPowerPointManage"
	WebIscmAppServiceAddSubTypeDevice                           Endpoint = "/v1/devService/addSubTypeDevice"
	WebIscmAppServiceBatchAddDevicesPropertis                   Endpoint = "/v1/devService/batchAddDevicesPropertis"
	WebIscmAppServiceBatchDelDevice                             Endpoint = "/v1/devService/batchDelDevice"
	WebIscmAppServiceBatchSavePowerDeviceTechnical              Endpoint = "/v1/devService/batchSavePowerDeviceTechnical"
	WebIscmAppServiceCheckDeviceModel                           Endpoint = "/v1/devService/checkDeviceModel"
	WebIscmAppServiceContactMessageOpera                        Endpoint = "/v1/powerStationService/contactMessageOpera"
	WebIscmAppServiceDelDevice                                  Endpoint = "/v1/devService/delDevice"
	WebIscmAppServiceDeleteDeviceFactory                        Endpoint = "/v1/devService/deleteDeviceFactory"
	WebIscmAppServiceDeleteDeviceType                           Endpoint = "/v1/devService/deleteDeviceType"
	WebIscmAppServiceDeleteMenu                                 Endpoint = "/v1/userService/deleteMenu"
	WebIscmAppServiceDeleteOneNotice                            Endpoint = "/v1/otherService/deleteOneNotice"
	WebIscmAppServiceDeleteOrgNodeInfo                          Endpoint = "/v1/orgService/deleteOrgNodeInfo"
	WebIscmAppServiceDeletePicture                              Endpoint = "/v1/powerStationService/deletePicture"
	WebIscmAppServiceDeletePointInfo                            Endpoint = "/v1/devService/deletePointInfo"
	WebIscmAppServiceDeletePowerDeviceChannl                    Endpoint = "/v1/devService/deletePowerDeviceChannl"
	WebIscmAppServiceDeletePowerDeviceModel                     Endpoint = "/v1/devService/deletePowerDeviceModel"
	WebIscmAppServiceDeletePowerDeviceParameterPage             Endpoint = "/v1/devService/deletePowerDeviceParameterPage"
	WebIscmAppServiceDeletePowerDeviceSubType                   Endpoint = "/v1/devService/deletePowerDeviceSubType"
	WebIscmAppServiceDeletePowerDeviceTechnical                 Endpoint = "/v1/devService/deletePowerDeviceTechnical"
	WebIscmAppServiceDeletePowerStore                           Endpoint = "/v1/otherService/deletePowerStore"
	WebIscmAppServiceDeleteProcessDefinition                    Endpoint = "/v1/faultService/deleteProcessDefinition"
	WebIscmAppServiceDeleteReport                               Endpoint = "/v1/reportService/deleteReport"
	WebIscmAppServiceDeleteUserNode                             Endpoint = "/v1/orgService/deleteUserNode"
	WebIscmAppServiceDeployProcess                              Endpoint = "/v1/faultService/deployProcess"
	WebIscmAppServiceEditProcessManageAction                    Endpoint = "/v1/userService/editProcessManageAction"
	WebIscmAppServiceFindImageInputStreamString                 Endpoint = "/v1/faultService/findImageInputStreamString"
	WebIscmAppServiceGetAllDevTypeList                          Endpoint = "/v1/devService/getAllDevTypeList"
	WebIscmAppServiceGetAllNodeByType                           Endpoint = "/v1/faultService/getAllNodeByType"
	WebIscmAppServiceGetAuthKey                                 Endpoint = "/v1/powerStationService/getAuthKey"
	WebIscmAppServiceGetAuthKeyList                             Endpoint = "/v1/devService/getAuthKeyList"
	WebIscmAppServiceGetCodeByType                              Endpoint = "/v1/powerStationService/getCodeByType"
	WebIscmAppServiceGetContactMessage                          Endpoint = "/v1/powerStationService/getContactMessage"
	WebIscmAppServiceGetCountryNew                              Endpoint = "/v1/commonService/getCountryNew"
	WebIscmAppServiceGetDefinitionIdByKey                       Endpoint = "/v1/faultService/getDefinitionIdByKey"
	WebIscmAppServiceGetDeploymentList                          Endpoint = "/v1/faultService/getDeploymentList"
	WebIscmAppServiceGetDeviceFactoryListByIds                  Endpoint = "/v1/devService/getDeviceFactoryListByIds"
	WebIscmAppServiceGetDeviceModel                             Endpoint = "/v1/devService/getDeviceModel"
	WebIscmAppServiceGetDevicePro                               Endpoint = "/v1/devService/getDevicePro"
	WebIscmAppServiceGetDeviceSubType                           Endpoint = "/v1/devService/getDeviceSubType"
	WebIscmAppServiceGetDeviceTechnical                         Endpoint = "/v1/devService/getDeviceTechnical"
	WebIscmAppServiceGetDeviceType                              Endpoint = "/v1/devService/getDeviceType"
	WebIscmAppServiceGetDeviceTypeInfoById                      Endpoint = "/v1/devService/getDeviceTypeInfoById"
	WebIscmAppServiceGetDutyUserList                            Endpoint = "/v1/userService/getDutyUserList"
	WebIscmAppServiceGetFatherPrivileges                        Endpoint = "/v1/userService/getFatherPrivileges"
	WebIscmAppServiceGetGroupManSettings                        Endpoint = "/v1/faultService/getGroupManSettings"
	WebIscmAppServiceGetGroupManSettingsMembers                 Endpoint = "/v1/faultService/getGroupManSettingsMembers"
	WebIscmAppServiceGetMaterialByListId                        Endpoint = "/v1/devService/getMaterialByListId"
	WebIscmAppServiceGetMaterialByType                          Endpoint = "/v1/devService/getMaterialByType"
	WebIscmAppServiceGetMaterialList                            Endpoint = "/v1/devService/getMaterialList"
	WebIscmAppServiceGetMaxDeviceIdByPsId                       Endpoint = "/v1/devService/getMaxDeviceIdByPsId"
	WebIscmAppServiceGetModelPoints                             Endpoint = "/v1/devService/getModelPoints"
	WebIscmAppServiceGetMoneyUnitList                           Endpoint = "/v1/commonService/getMoneyUnitList"
	WebIscmAppServiceGetNamecnNew                               Endpoint = "/v1/commonService/getNamecnNew"
	WebIscmAppServiceGetNationList                              Endpoint = "/v1/commonService/getNationList"
	WebIscmAppServiceGetOperationRecord                         Endpoint = "/v1/commonService/getOperationRecord"
	WebIscmAppServiceGetOrgAndChildBasicInfoOptions             Endpoint = "/v1/orgService/getOrgAndChildBasicInfoOptions"
	WebIscmAppServiceGetOrgAndStateAndCode                      Endpoint = "/v1/userService/getOrgAndStateAndCode"
	WebIscmAppServiceGetOrgForPs                                Endpoint = "/v1/powerStationService/getOrgForPs"
	WebIscmAppServiceGetOrgList                                 Endpoint = "/v1/orgService/getOrgList"
	WebIscmAppServiceGetOrgListForUser                          Endpoint = "/v1/orgService/getOrgListForUser"
	WebIscmAppServiceGetOrgNodeInfo                             Endpoint = "/v1/orgService/getOrgNodeInfo"
	WebIscmAppServiceGetOrgStationList                          Endpoint = "/v1/orgService/getOrgStationList"
	WebIscmAppServiceGetOrgStationListByPage                    Endpoint = "/v1/orgService/getOrgStationListByPage"
	WebIscmAppServiceGetOrgUserList                             Endpoint = "/v1/userService/getOrgUserList"
	WebIscmAppServiceGetOrgUserMapData                          Endpoint = "/v1/faultService/getOrgUserMapData"
	WebIscmAppServiceGetOrgZtree                                Endpoint = "/v1/orgService/getOrgZtree"
	WebIscmAppServiceGetOrgZtree4User                           Endpoint = "/v1/orgService/getOrgZtree4User"
	WebIscmAppServiceGetOrgZtreeAsync                           Endpoint = "/v1/orgService/getOrgZtreeAsync"
	WebIscmAppServiceGetOrgZtreeForUser                         Endpoint = "/v1/orgService/getOrgZtreeForUser"
	WebIscmAppServiceGetPictureList                             Endpoint = "/v1/powerStationService/getPictureList"
	WebIscmAppServiceGetPointInfo                               Endpoint = "/v1/devService/getPointInfo"
	WebIscmAppServiceGetPointInfoPage                           Endpoint = "/v1/devService/getPointInfoPage"
	WebIscmAppServiceGetPowerDevice                             Endpoint = "/v1/devService/getPowerDevice"
	WebIscmAppServiceGetPowerDeviceChannl                       Endpoint = "/v1/devService/getPowerDeviceChannl"
	WebIscmAppServiceGetPowerDeviceFactory                      Endpoint = "/v1/devService/getPowerDeviceFactory"
	WebIscmAppServiceGetPowerDeviceFactoryListCount             Endpoint = "/v1/devService/getPowerDeviceFactoryListCount"
	WebIscmAppServiceGetPowerDeviceInfo                         Endpoint = "/v1/devService/getPowerDeviceInfo"
	WebIscmAppServiceGetPowerDeviceModelList                    Endpoint = "/v1/devService/getPowerDeviceModelList"
	WebIscmAppServiceGetPowerDeviceModelTechList                Endpoint = "/v1/devService/getPowerDeviceModelTechList"
	WebIscmAppServiceGetPowerDeviceTypeList                     Endpoint = "/v1/devService/getPowerDeviceTypeList"
	WebIscmAppServiceGetPowerPlanList                           Endpoint = "/v1/powerStationService/getPowerPlanList"
	WebIscmAppServiceGetPowerStation                            Endpoint = "/v1/otherService/getPowerStationStore"
	WebIscmAppServiceGetPowerStationInfo                        Endpoint = "/v1/powerStationService/getPowerStationInfoForBackSys"
	WebIscmAppServiceGetPowerStationList                        Endpoint = "/v1/powerStationService/getPowerStationList"
	WebIscmAppServiceGetPowerStore                              Endpoint = "/v1/otherService/getPowerStore"
	WebIscmAppServiceGetProvcnNew                               Endpoint = "/v1/commonService/getProvcnNew"
	WebIscmAppServiceGetPsTreeMenu                              Endpoint = "/v1/devService/getPsTreeMenu"
	WebIscmAppServiceGetRoleByUserIds                           Endpoint = "/v1/userService/getRoleByUserIds"
	WebIscmAppServiceGetRootOrgInfoByUserId                     Endpoint = "/v1/userService/getRootOrgInfoByUserId"
	WebIscmAppServiceGetSettingUserMapData                      Endpoint = "/v1/faultService/getSettingUserMapData"
	WebIscmAppServiceGetStateNew                                Endpoint = "/v1/commonService/getStateNew"
	WebIscmAppServiceGetSubTypeDevice                           Endpoint = "/v1/devService/getSubTypeDevice"
	WebIscmAppServiceGetSysHomeList2                            Endpoint = "/v1/userService/getSysHomeList2"
	WebIscmAppServiceGetSysMenu                                 Endpoint = "/v1/userService/getSysMenu"
	WebIscmAppServiceGetSysOrgPro                               Endpoint = "/v1/orgService/getSysOrgPro"
	WebIscmAppServiceGetSysUser                                 Endpoint = "/v1/userService/getSysUser"
	WebIscmAppServiceGetSystemOrgInfo                           Endpoint = "/v1/orgService/getSystemOrgInfo"
	WebIscmAppServiceGetSystemRoleInfo                          Endpoint = "/v1/userService/getSystemRoleInfo"
	WebIscmAppServiceGetSystemRoleList2                         Endpoint = "/v1/userService/getSystemRoleList2"
	WebIscmAppServiceGetTownValueNew                            Endpoint = "/v1/commonService/getTownValueNew"
	WebIscmAppServiceGetUserMenuLs                              Endpoint = "/v1/userService/getUserMenuLs"
	WebIscmAppServiceGetUserOrgPage                             Endpoint = "/v1/orgService/getUserOrgPage"
	WebIscmAppServiceGetVillageList                             Endpoint = "/v1/commonService/getVillageList"
	WebIscmAppServiceGetVillageListNew                          Endpoint = "/v1/commonService/getVillageListNew"
	WebIscmAppServiceGetZtreeAsyncSysMenu                       Endpoint = "/v1/userService/getZtreeAsyncSysMenu"
	WebIscmAppServiceGetZtreeChildMenu                          Endpoint = "/v1/devService/getZtreeChildMenu"
	WebIscmAppServiceGetZtreeMenu                               Endpoint = "/v1/devService/getZtreeMenu"
	WebIscmAppServiceGetZtreeSysMenu                            Endpoint = "/v1/userService/getZtreeSysMenu"
	WebIscmAppServiceGetZtreeSysMenu2                           Endpoint = "/v1/userService/getZtreeSysMenu2"
	WebIscmAppServiceGoToDevicePropertyPage                     Endpoint = "/v1/devService/goToDevicePropertyPage"
	WebIscmAppServiceIsCanAddUser                               Endpoint = "/v1/userService/isCanAddUser"
	WebIscmAppServiceIsHasIrradiationData                       Endpoint = "/v1/powerStationService/isHasIrradiationData"
	WebIscmAppServiceIsHasPlan                                  Endpoint = "/v1/powerStationService/isHasPlan"
	WebIscmAppServiceLoadDevice                                 Endpoint = "/v1/devService/loadDevice"
	WebIscmAppServiceModelPointsPage                            Endpoint = "/v1/devService/modelPointsPage"
	WebIscmAppServiceModifyDevice                               Endpoint = "/v1/devService/modifyDevicePre"
	WebIscmAppServiceModifyPowerDeviceChannl                    Endpoint = "/v1/devService/modifyPowerDeviceChannl"
	WebIscmAppServiceModifySysOrg                               Endpoint = "/v1/orgService/modifySysOrg"
	WebIscmAppServiceModifySystemMenu                           Endpoint = "/v1/userService/modifySystemMenu"
	WebIscmAppServiceModifySystemOrgNode                        Endpoint = "/v1/orgService/modifySystemOrgNode"
	WebIscmAppServiceModifySystemRole                           Endpoint = "/v1/userService/modifySystemRole"
	WebIscmAppServiceModifySystemUser                           Endpoint = "/v1/userService/modifySystemUser"
	WebIscmAppServicePublishNotice                              Endpoint = "/v1/otherService/publishNotice"
	WebIscmAppServiceQueryDeviceList                            Endpoint = "/v1/devService/queryDeviceListForBackSys"
	WebIscmAppServiceQueryDeviceListForBackSys                  Endpoint = "/v1/devService/queryDeviceListForBackSys"
	WebIscmAppServiceQueryDutyType                              Endpoint = "/v1/otherService/queryDutyType"
	WebIscmAppServiceQueryReportDataById                        Endpoint = "/v1/reportService/queryReportDataById"
	WebIscmAppServiceResetPasW                                  Endpoint = "/v1/userService/resetPasW"
	WebIscmAppServiceSaveAuthKey                                Endpoint = "/v1/devService/saveAuthKey"
	WebIscmAppServiceSaveDevice                                 Endpoint = "/v1/devService/saveDevice"
	WebIscmAppServiceSaveDeviceFactory                          Endpoint = "/v1/devService/saveDeviceFactory"
	WebIscmAppServiceSaveDeviceType                             Endpoint = "/v1/devService/saveDeviceType"
	WebIscmAppServiceSaveIrradiationData                        Endpoint = "/v1/powerStationService/saveIrradiationData"
	WebIscmAppServiceSaveModelPoints                            Endpoint = "/v1/devService/saveModelPoints"
	WebIscmAppServiceSaveNewNotice                              Endpoint = "/v1/otherService/saveNewNotice"
	WebIscmAppServiceSaveOrUpdateReport                         Endpoint = "/v1/reportService/saveOrUpdateReport"
	WebIscmAppServiceSaveOrgNode                                Endpoint = "/v1/orgService/saveOrgNode"
	WebIscmAppServiceSaveOrgUsers                               Endpoint = "/v1/faultService/saveOrgUsers"
	WebIscmAppServiceSavePicture                                Endpoint = "/v1/powerStationService/savePicture"
	WebIscmAppServiceSavePointManage                            Endpoint = "/v1/devService/savePointManage"
	WebIscmAppServiceSavePowerDeviceChannl                      Endpoint = "/v1/devService/savePowerDeviceChannl"
	WebIscmAppServiceSavePowerDeviceModel                       Endpoint = "/v1/devService/savePowerDeviceModel"
	WebIscmAppServiceSavePowerDeviceParameterPage               Endpoint = "/v1/devService/savePowerDeviceParameterPage"
	WebIscmAppServiceSavePowerDeviceSubType                     Endpoint = "/v1/devService/savePowerDeviceSubType"
	WebIscmAppServiceSavePowerDeviceTechnical                   Endpoint = "/v1/devService/savePowerDeviceTechnical"
	WebIscmAppServiceSavePowerPlan                              Endpoint = "/v1/powerStationService/savePowerPlan"
	WebIscmAppServiceSavePowerStationByPowerStore               Endpoint = "/v1/otherService/savePowerStationByPowerStore"
	WebIscmAppServiceSavePowerStore                             Endpoint = "/v1/otherService/savePowerStore"
	WebIscmAppServiceSavePsOrg                                  Endpoint = "/v1/powerStationService/savePsOrg"
	WebIscmAppServiceSaveRelDevice                              Endpoint = "/v1/devService/saveRelDevice"
	WebIscmAppServiceSaveRoleAssign                             Endpoint = "/v1/userService/saveRoleAssign"
	WebIscmAppServiceSaveSysMenu                                Endpoint = "/v1/userService/saveSysMenu"
	WebIscmAppServiceSaveSysOrg                                 Endpoint = "/v1/orgService/saveSysOrg"
	WebIscmAppServiceSaveSysRole                                Endpoint = "/v1/userService/saveSysRole"
	WebIscmAppServiceSaveSysUser                                Endpoint = "/v1/userService/saveSysUser"
	WebIscmAppServiceSaveUserNode                               Endpoint = "/v1/orgService/saveUserNode"
	WebIscmAppServiceSaveUserRole                               Endpoint = "/v1/userService/saveUserRole"
	WebIscmAppServiceSearchIrradiationData                      Endpoint = "/v1/powerStationService/searchIrradiationData"
	WebIscmAppServiceSearchTechnicalNums                        Endpoint = "/v1/devService/searchTechnicalNums"
	WebIscmAppServiceSelectDeviceTypeByPsId                     Endpoint = "/v1/devService/selectDeviceTypeByPsId"
	WebIscmAppServiceSelectPowerDeviceTechnicals                Endpoint = "/v1/devService/selectPowerDeviceTechnicals"
	WebIscmAppServiceSelectPowerDeviceType                      Endpoint = "/v1/devService/selectPowerDeviceType"
	WebIscmAppServiceSetupUserRole4AddUser                      Endpoint = "/v1/userService/setupUserRole4AddUser"
	WebIscmAppServiceStartWorkFlow                              Endpoint = "/v1/faultService/startWorkFlow"
	WebIscmAppServiceUpdateDevice                               Endpoint = "/v1/devService/updateDevice"
	WebIscmAppServiceUpdateDeviceType                           Endpoint = "/v1/devService/updateDeviceType"
	WebIscmAppServiceUpdateFaultLevel                           Endpoint = "/v1/faultService/updateFaultLevel"
	WebIscmAppServiceUpdateNotice                               Endpoint = "/v1/otherService/updateNotice"
	WebIscmAppServiceUpdatePointInfo                            Endpoint = "/v1/devService/updatePointInfo"
	WebIscmAppServiceUpdatePowerDeviceModel                     Endpoint = "/v1/devService/updatePowerDeviceModel"
	WebIscmAppServiceUpdatePowerDeviceParameterPage             Endpoint = "/v1/devService/updatePowerDeviceParameterPage"
	WebIscmAppServiceUpdatePowerDeviceSubType                   Endpoint = "/v1/devService/updatePowerDeviceSubType"
	WebIscmAppServiceUpdatePowerDeviceTechnical                 Endpoint = "/v1/devService/updatePowerDeviceTechnical"
	WebIscmAppServiceUpdateProcessManage                        Endpoint = "/v1/userService/updateProcessManage"
	WebIscmAppServiceUpdateSysOrgPro                            Endpoint = "/v1/orgService/updateSysOrgPro"
	WebIscmAppServiceUpdateSysRoleValidFlag                     Endpoint = "/v1/userService/updateSysRoleValidFlag"
	WebIscmAppServiceUpdateUserValidFlag                        Endpoint = "/v1/userService/updateUserValidFlag"
	WebIscmAppServiceUpdateValidFlag                            Endpoint = "/v1/devService/updateValidFlag"
	WebIscmAppServiceViewDeviceModel                            Endpoint = "/v1/devService/viewDeviceModel"
	WebIscmAppServiceViewDeviceParameter                        Endpoint = "/v1/devService/viewDeviceParameter"
	WebIscmAppServiceWorkFlowImplementStep                      Endpoint = "/v1/faultService/workFlowImplementStep"
	WebIscmAppServiceWorkFlowIsStart                            Endpoint = "/v1/faultService/workFlowIsStart"
	WebIscmAppServiceWorkFlowTransferStep                       Endpoint = "/v1/faultService/workFlowTransferStep"
)

type AppServiceCommunicationModuleDetailInput struct {
	Sn string `json:"sn"`
}

type AppServiceCommunicationModuleDetailOutput struct {
	CardFlowInfoList []json.RawMessage `json:"cardFlowInfoList"`
	SetMealInfoList  []json.RawMessage `json:"setMealInfoList"`
}

type AppServiceDevicePointsDataFromMySqlInput struct {
	PsKey string `json:"ps_key"`
}

type AppServiceDevicePointsDataFromMySqlOutput struct {
	DevicePointData []AppServiceDevicePointsDataFromMySqlOutputDevicePointDataItem `json:"device_point_data"`
}

type AppServiceDevicePointsDataFromMySqlOutputDevicePointDataItem struct {
	AlarmCount              Number          `json:"alarm_count"`
	DevFaultStatus          Number          `json:"dev_fault_status"`
	DevStatus               Number          `json:"dev_status"`
	DevUpdateTime           string          `json:"dev_update_time"`
	FaultCount              Number          `json:"fault_count"`
	InstallerAlarmCount     Number          `json:"installer_alarm_count"`
	InstallerDevFaultStatus Number          `json:"installer_dev_fault_status"`
	InstallerFaultCount     Number          `json:"installer_fault_count"`
	OwnerAlarmCount         Number          `json:"owner_alarm_count"`
	OwnerDevFaultStatus     Number          `json:"owner_dev_fault_status"`
	OwnerFaultCount         Number          `json:"owner_fault_count"`
	P1                      json.RawMessage `json:"p1"`
	P1001                   json.RawMessage `json:"p1001"`
	P1002                   json.RawMessage `json:"p1002"`
	P1005                   json.RawMessage `json:"p1005"`
	P1302                   json.RawMessage `json:"p1302"`
	P14                     json.RawMessage `json:"p14"`
	P2                      json.RawMessage `json:"p2"`
	P202                    json.RawMessage `json:"p202"`
	P210                    json.RawMessage `json:"p210"`
	P24                     json.RawMessage `json:"p24"`
	P66                     json.RawMessage `json:"p66"`
	P8018                   json.RawMessage `json:"p8018"`
	P8030                   json.RawMessage `json:"p8030"`
	P8031                   json.RawMessage `json:"p8031"`
	P8062                   json.RawMessage `json:"p8062"`
	P8063                   json.RawMessage `json:"p8063"`
	P81002                  json.RawMessage `json:"p81002"`
	P81022                  json.RawMessage `json:"p81022"`
	P81023                  json.RawMessage `json:"p81023"`
	P81202                  json.RawMessage `json:"p81202"`
	P81203                  json.RawMessage `json:"p81203"`
	PsKey                   string          `json:"ps_key"`
	UpdateTime              string          `json:"update_time"`
	UpdateUser              Number          `json:"update_user"`
	UUID                    Number          `json:"uuid"`
}

type AppServiceEnergyTrendOutput struct {
	Echartunit string                               `json:"echartunit"`
	EndTime    string                               `json:"endTime"`
	EnergyMap  AppServiceEnergyTrendOutputEnergyMap `json:"energyMap"`
	Energyunit string                               `json:"energyunit"`
	PowerMap   AppServiceEnergyTrendOutputPowerMap  `json:"powerMap"`
}

type AppServiceEnergyTrendOutputEnergyMap struct {
	ValStr string `json:"valStr"`
}

type AppServiceEnergyTrendOutputPowerMap struct {
	Dates  []string `json:"dates"`
	Units  string   `json:"units"`
	ValStr string   `json:"valStr"`
}

type AppServiceExportParamSettingValPDFInput struct {
	TaskId string `json:"task_id"`
}

type AppServiceExportParamSettingValPDFOutput struct {
	Code            Number `json:"code"`
	ReturnValPdfURL string `json:"return_val_pdf_url"`
}

type AppServiceExportPlantReportPDFInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceExportPlantReportPDFOutput struct {
	Code string `json:"code"`
}

type AppServiceFindCodeValueListInput struct {
	CodeType string `json:"code_type"`
}

type AppServiceFindEnvironmentInfoInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceFindPsTypeInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceFindPsTypeOutput = []AppServiceFindPsTypeOutputItem

type AppServiceFindPsTypeOutputItem struct {
	PsType    Number `json:"ps_type"`
	SysScheme Number `json:"sys_scheme"`
}

type AppServiceGetAPIServiceInfoOutput struct {
	ServiceVersion string `json:"service_version"`
}

type AppServiceGetAllDeviceByPsIdInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetAllPowerDeviceSetNameOutput = []AppServiceGetAllPowerDeviceSetNameOutputItem

type AppServiceGetAllPowerDeviceSetNameOutputItem struct {
	Remark  string `json:"remark"`
	SetId   Number `json:"set_id"`
	SetName string `json:"set_name"`
}

type AppServiceGetAllPowerRobotViewInfoByPsIdInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetAllPowerRobotViewInfoByPsIdOutput struct {
	ViewInfoList []json.RawMessage `json:"viewInfoList"`
}

type AppServiceGetAllPsIdByOrgIdsInput struct {
	OrgIds string `json:"orgIds"`
}

type AppServiceGetAllPsIdByOrgIdsOutput = []string

type AppServiceGetAreaListOutput struct {
	PageList []AppServiceGetAreaListOutputPageListItem `json:"pageList"`
	RowCount Number                                    `json:"rowCount"`
}

type AppServiceGetAreaListOutputPageListItem struct {
	OrgId             Number    `json:"org_id"`
	OrgName           string    `json:"org_name"`
	StationCount      Number    `json:"station_count"`
	FaultStationCount Number    `json:"fault_station_count"`
	IsHaveEsPs        Bool      `json:"is_have_es_ps"`
	IsLeaf            Bool      `json:"is_leaf"`
	P83048            UnitValue `json:"p83048"`
	P83049            UnitValue `json:"p83049"`
	P83050            UnitValue `json:"p83050"`
	P83051            UnitValue `json:"p83051"`
	PlanMonth         string    `json:"plan_month"`
	TodayEnergy       UnitValue `json:"today_energy"`
	TotalEnergy       UnitValue `json:"total_energy"`
}

type AppServiceGetBatchNewestPointDataInput struct {
	PointIds string `json:"ps_key_points"`
}

type AppServiceGetChnnlListByPsIdInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetChnnlListByPsIdOutput struct {
	PageList []AppServiceGetChnnlListByPsIdOutputPageListItem `json:"pageList"`
	RowCount Number                                           `json:"rowCount"`
}

type AppServiceGetChnnlListByPsIdOutputPageListItem struct {
	PsId           Number          `json:"ps_id"`
	Sn             string          `json:"sn"`
	ChannelId      Number          `json:"chnnl_id"`
	ChannelName    string          `json:"chnnl_name"`
	ChannelDesc    json.RawMessage `json:"chnnl_desc"`
	CreateTime     string          `json:"create_time"`
	UpdateDate     string          `json:"update_date"`
	DataFlag       Number          `json:"data_flag"`
	DataFlagDetail Number          `json:"data_flag_detail"`
	IsAuto         Bool            `json:"is_auto"`
	IsEnable       Bool            `json:"is_enable"`
	IsSure         Bool            `json:"is_sure"`
	ProtocolType   json.RawMessage `json:"protocol_type"`
}

type AppServiceGetCloudListOutput struct {
	CloudList    []AppServiceGetCloudListOutputCloudListItem `json:"cloud_list"`
	CurrentCloud AppServiceGetCloudListOutputCurrentCloud    `json:"current_cloud"`
}

type AppServiceGetCloudListOutputCloudListItem struct {
	CloudId    Number `json:"cloud_id"`
	CloudName  string `json:"cloud_name"`
	GatewayURL string `json:"gateway_url"`
	OrderId    Number `json:"order_id"`
	ServiceURL string `json:"service_url"`
	Value      string `json:"value"`
	ValueDeDe  string `json:"value_de_de"`
	ValueEnUs  string `json:"value_en_us"`
	ValueEsEs  string `json:"value_es_es"`
	ValueFrFr  string `json:"value_fr_fr"`
	ValueItIt  string `json:"value_it_it"`
	ValueJaJp  string `json:"value_ja_jp"`
	ValueKoKr  string `json:"value_ko_kr"`
	ValueNlNl  string `json:"value_nl_nl"`
	ValuePlPl  string `json:"value_pl_pl"`
	ValuePtBr  string `json:"value_pt_br"`
	ValuePtPt  string `json:"value_pt_pt"`
	ValueTrTr  string `json:"value_tr_tr"`
	ValueViVn  string `json:"value_vi_vn"`
	ValueZhCn  string `json:"value_zh_cn"`
	ValueZhTw  string `json:"value_zh_tw"`
	WebURL     string `json:"web_url"`
}

type AppServiceGetCloudListOutputCurrentCloud struct {
	CloudId    Number `json:"cloud_id"`
	CloudName  string `json:"cloud_name"`
	GatewayURL string `json:"gateway_url"`
	OrderId    Number `json:"order_id"`
	ServiceURL string `json:"service_url"`
	Value      string `json:"value"`
	ValueDeDe  string `json:"value_de_de"`
	ValueEnUs  string `json:"value_en_us"`
	ValueEsEs  string `json:"value_es_es"`
	ValueFrFr  string `json:"value_fr_fr"`
	ValueItIt  string `json:"value_it_it"`
	ValueJaJp  string `json:"value_ja_jp"`
	ValueKoKr  string `json:"value_ko_kr"`
	ValueNlNl  string `json:"value_nl_nl"`
	ValuePlPl  string `json:"value_pl_pl"`
	ValuePtBr  string `json:"value_pt_br"`
	ValuePtPt  string `json:"value_pt_pt"`
	ValueTrTr  string `json:"value_tr_tr"`
	ValueViVn  string `json:"value_vi_vn"`
	ValueZhCn  string `json:"value_zh_cn"`
	ValueZhTw  string `json:"value_zh_tw"`
	WebURL     string `json:"web_url"`
}

type AppServiceGetCommunicationDeviceConfigInfoOutput = []AppServiceGetCommunicationDeviceConfigInfoOutputItem

type AppServiceGetCommunicationDeviceConfigInfoOutputItem struct {
	TypeId                 Number `json:"type_id"`
	DeviceName             string `json:"device_name"`
	CustomTopic            string `json:"custom_topic"`
	Remark                 string `json:"remark"`
	IsNeedModbus           Bool   `json:"is_need_modbus"`
	IsSupportParamSet      Bool   `json:"is_support_param_set"`
	IsSupportRemoteUpgrade Bool   `json:"is_support_remote_upgrade"`
	IsSupportTimezoneSet   Bool   `json:"is_support_timezone_set"`
	IsThirdParty           Bool   `json:"is_third_party"`
}

type AppServiceGetCustomerListOutput = []AppServiceGetCustomerListOutputItem

type AppServiceGetCustomerListOutputItem struct {
	CustomerCode string `json:"customer_code"`
	CustomerName string `json:"customer_name"`
	FactoryId    Number `json:"factory_id"`
}

type AppServiceGetDevInstalledPowerByPsIdInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetDevInstalledPowerByPsIdOutput struct {
	PageList   []AppServiceGetDevInstalledPowerByPsIdOutputPageListItem `json:"pageList"`
	RowCount   Number                                                   `json:"rowCount"`
	CurPage    Number                                                   `json:"curPage"`
	IsMore     Number                                                   `json:"isMore"`
	Size       Number                                                   `json:"size"`
	StartIndex Number                                                   `json:"startIndex"`
	TotalPage  Number                                                   `json:"totalPage"`
}

type AppServiceGetDevInstalledPowerByPsIdOutputPageListItem struct {
	PsKey         string          `json:"ps_key"`
	PsId          Number          `json:"ps_id"`
	DeviceType    Number          `json:"device_type"`
	DeviceName    string          `json:"device_name"`
	UUID          Number          `json:"uuid"`
	CountryId     Number          `json:"country_id"`
	GridId        json.RawMessage `json:"grid_id"`
	PropertyCode  string          `json:"property_code"`
	PropertyValue string          `json:"property_value"`
	RatedPower    string          `json:"rated_power"`
}

type AppServiceGetDevRecordInput struct {
	PsKey string `json:"ps_key"`
	Uuid  string `json:"uuid"`
}

type AppServiceGetDeviceListDevice struct {
	PsKey                   string          `json:"ps_key"`
	PsId                    Number          `json:"ps_id"`
	DeviceType              Number          `json:"device_type"`
	DeviceCode              Number          `json:"device_code"`
	ChannelId               Number          `json:"chnnl_id"`
	Sn                      string          `json:"sn"`
	FactoryName             string          `json:"factory_name"`
	AttrId                  Number          `json:"attr_id"`
	CommandStatus           Number          `json:"command_status"`
	ConnectState            Bool            `json:"connect_state"`
	DataFlag                Number          `json:"data_flag"`
	DataFlagDetail          Number          `json:"data_flag_detail"`
	DevFaultStatus          Number          `json:"dev_fault_status"`
	DevStatus               Bool            `json:"dev_status"`
	DeviceArea              string          `json:"device_area"`
	DeviceFactoryDate       string          `json:"device_factory_date"`
	DeviceId                Number          `json:"device_id"`
	DeviceModel             string          `json:"device_model"`
	DeviceModelCode         string          `json:"device_model_code"`
	DeviceModelId           Number          `json:"device_model_id"`
	DeviceName              string          `json:"device_name"`
	DeviceProSn             string          `json:"device_pro_sn"`
	DeviceState             Number          `json:"device_state"`
	DeviceSubType           json.RawMessage `json:"device_sub_type"`
	DeviceSubTypeName       json.RawMessage `json:"device_sub_type_name"`
	IsCountryCheck          Bool            `json:"is_country_check"`
	IsHasFunctionEnum       Bool            `json:"is_has_function_enum"`
	IsHasTheAbility         Bool            `json:"is_has_the_ability"`
	IsInit                  Bool            `json:"is_init"`
	IsReadSet               Bool            `json:"is_read_set"`
	IsReplacing             Bool            `json:"is_replacing"`
	IsReset                 Bool            `json:"is_reset"`
	IsSecond                Bool            `json:"is_second"`
	IsThirdParty            Bool            `json:"is_third_party"`
	InstallerDevFaultStatus Number          `json:"installer_dev_fault_status"`
	InverterModelType       Number          `json:"inverter_model_type"`
	ModuleUUID              Number          `json:"module_uuid"`
	OwnerDevFaultStatus     Number          `json:"owner_dev_fault_status"`
	P24                     json.RawMessage `json:"p24"`
	Posx                    json.RawMessage `json:"posx"`
	Posy                    json.RawMessage `json:"posy"`
	RelState                Bool            `json:"rel_state"`
	TypeName                string          `json:"type_name"`
	UUID                    Number          `json:"uuid"`
}

type AppServiceGetDeviceListInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetDeviceListOutput struct {
	PageList []AppServiceGetDeviceListDevice `json:"pageList"`
	RowCount Number                          `json:"rowCount"`
}

type AppServiceGetDeviceModelInfoListOutput = []AppServiceGetDeviceModelInfoListOutputItem

type AppServiceGetDeviceModelInfoListOutputItem struct {
	ComType           string `json:"com_type"`
	DeviceFactoryId   string `json:"device_factory_id"`
	DeviceFactoryName string `json:"device_factory_name"`
	DeviceModel       string `json:"device_model"`
	DeviceModelCode   string `json:"device_model_code"`
	DeviceModelId     Number `json:"device_model_id"`
	DeviceType        Number `json:"device_type"`
	IsRemoteUpgrade   Bool   `json:"is_remote_upgrade"`
}

type AppServiceGetDevicePointMinuteDataListDataPoint struct {
	TimeStamp             string               `json:"time_stamp"`
	Points                map[string]UnitValue `json:"points"`
	IsPlatformDefaultUnit Bool                 `json:"is_platform_default_unit"`
}

type AppServiceGetDevicePointMinuteDataListInput struct {
	PsKey          string `json:"ps_key"`
	Points         string `json:"points"`
	StartTimeStamp string `json:"start_time_stamp"`
	EndTimeStamp   string `json:"end_time_stamp"`
}

type AppServiceGetDevicePointMinuteDataListOutput struct {
	Data []AppServiceGetDevicePointMinuteDataListDataPoint `json:"data"`
}

type AppServiceGetDevicePointsInput struct {
	PointId PointID `json:"point_id"`
}

type AppServiceGetDeviceTypeInfoListOutput = []AppServiceGetDeviceTypeInfoListOutputItem

type AppServiceGetDeviceTypeInfoListOutputItem struct {
	DeviceType      Number `json:"device_type"`
	IsRemoteUpgrade Bool   `json:"is_remote_upgrade"`
	TypeCode        Number `json:"type_code"`
	TypeName        string `json:"type_name"`
}

type AppServiceGetDeviceTypeListOutput struct {
	DeviceTypeList []AppServiceGetDeviceTypeListOutputDeviceTypeListItem `json:"deviceTypeList"`
}

type AppServiceGetDeviceTypeListOutputDeviceTypeListItem struct {
	DeviceType     Number `json:"device_type"`
	DevListOrderId Number `json:"dev_list_order_id"`
	TypeName       string `json:"type_name"`
}

type AppServiceGetEncryptPublicKeyOutput = string

type AppServiceGetFaultCountOutput = Number

type AppServiceGetFaultDetailInput struct {
	FaultCode string `json:"fault_code"`
}

type AppServiceGetFaultMsgByFaultCodeInput struct {
	FaultCode string `json:"fault_code"`
}

type AppServiceGetFaultMsgListWithYYYYMMOutput = []AppServiceGetFaultMsgListWithYYYYMMOutputItem

type AppServiceGetFaultMsgListWithYYYYMMOutputItem struct {
	CreateTime    Number `json:"create_time"`
	FaultCode     string `json:"fault_code"`
	FaultLevel    Number `json:"fault_level"`
	FaultReason   string `json:"fault_reason"`
	FaultType     Number `json:"fault_type"`
	FaultTypeCode Number `json:"fault_type_code"`
	Id            Number `json:"id"`
	PsId          Number `json:"ps_id"`
	PsKey         string `json:"ps_key"`
	UUID          Number `json:"uuid"`
}

type AppServiceGetHistoryInfoInput struct {
	DateType string `json:"date_type"`
	DateId   string `json:"date_id"`
}

type AppServiceGetHouseholdStoragePsReportDayData struct {
	JthdMap         UnitValue                                                         `json:"jthd_map"`
	JthdMapVirgin   UnitValue                                                         `json:"jthd_map_virgin"`
	JtydMap         UnitValue                                                         `json:"jtyd_map"`
	JtydMapVirgin   UnitValue                                                         `json:"jtyd_map_virgin"`
	ZfzyMap         UnitValue                                                         `json:"zfzy_map"`
	ZfzyMapVirgin   UnitValue                                                         `json:"zfzy_map_virgin"`
	ZjzzMap         UnitValue                                                         `json:"zjzz_map"`
	ZjzzMapVirgin   UnitValue                                                         `json:"zjzz_map_virgin"`
	P83072Map       UnitValue                                                         `json:"p83072_map"`
	P83072MapVirgin UnitValue                                                         `json:"p83072_map_virgin"`
	P83077Map       UnitValue                                                         `json:"p83077_map"`
	P83077MapVirgin UnitValue                                                         `json:"p83077_map_virgin"`
	P83088Map       UnitValue                                                         `json:"p83088_map"`
	P83088MapVirgin UnitValue                                                         `json:"p83088_map_virgin"`
	P83089Map       UnitValue                                                         `json:"p83089_map"`
	P83089MapVirgin UnitValue                                                         `json:"p83089_map_virgin"`
	P83097Map       UnitValue                                                         `json:"p83097_map"`
	P83097MapVirgin UnitValue                                                         `json:"p83097_map_virgin"`
	P83102Map       UnitValue                                                         `json:"p83102_map"`
	P83102MapVirgin UnitValue                                                         `json:"p83102_map_virgin"`
	P83118Map       UnitValue                                                         `json:"p83118_map"`
	P83118MapVirgin UnitValue                                                         `json:"p83118_map_virgin"`
	P83119Map       UnitValue                                                         `json:"p83119_map"`
	P83119MapVirgin UnitValue                                                         `json:"p83119_map_virgin"`
	P83120Map       UnitValue                                                         `json:"p83120_map"`
	P83120MapVirgin UnitValue                                                         `json:"p83120_map_virgin"`
	P83121          Number                                                            `json:"p83121"`
	P83122          Number                                                            `json:"p83122"`
	PointData15List []AppServiceGetHouseholdStoragePsReportDayDataPointData15ListItem `json:"point_data_15_list"`
}

type AppServiceGetHouseholdStoragePsReportDayDataPointData15ListItem struct {
	TimeStamp  string `json:"time_stamp"`
	Zfzy       Number `json:"zfzy"`
	ZfzyUnit   string `json:"zfzy_unit"`
	P83076     Number `json:"p83076"`
	P83076Unit string `json:"p83076_unit"`
	P83080     Number `json:"p83080"`
	P83080Unit string `json:"p83080_unit"`
	P83086     Number `json:"p83086"`
	P83086Unit string `json:"p83086_unit"`
	P83087     Number `json:"p83087"`
	P83087Unit string `json:"p83087_unit"`
	P83096     Number `json:"p83096"`
	P83096Unit string `json:"p83096_unit"`
	P83101     Number `json:"p83101"`
	P83101Unit string `json:"p83101_unit"`
	P83106     Number `json:"p83106"`
	P83106Unit string `json:"p83106_unit"`
	P83128     Number `json:"p83128"`
	P83128Unit string `json:"p83128_unit"`
}

type AppServiceGetHouseholdStoragePsReportInput struct {
	DateId   string `json:"date_id"`
	DateType string `json:"date_type"`
	PsId     Number `json:"ps_id"`
}

type AppServiceGetHouseholdStoragePsReportMonthData struct {
	JthdMap          UnitValue                                                            `json:"jthd_map"`
	JthdMapVirgin    UnitValue                                                            `json:"jthd_map_virgin"`
	JtydMap          UnitValue                                                            `json:"jtyd_map"`
	JtydMapVirgin    UnitValue                                                            `json:"jtyd_map_virgin"`
	ZfzyMap          UnitValue                                                            `json:"zfzy_map"`
	ZfzyMapVirgin    UnitValue                                                            `json:"zfzy_map_virgin"`
	ZjzzMap          UnitValue                                                            `json:"zjzz_map"`
	ZjzzMapVirgin    UnitValue                                                            `json:"zjzz_map_virgin"`
	P83073Map        UnitValue                                                            `json:"p83073_map"`
	P83073MapVirgin  UnitValue                                                            `json:"p83073_map_virgin"`
	P83078Map        UnitValue                                                            `json:"p83078_map"`
	P83078MapVirgin  UnitValue                                                            `json:"p83078_map_virgin"`
	P83088Map        UnitValue                                                            `json:"p83088_map"`
	P83088MapVirgin  UnitValue                                                            `json:"p83088_map_virgin"`
	P83091Map        UnitValue                                                            `json:"p83091_map"`
	P83091MapVirgin  UnitValue                                                            `json:"p83091_map_virgin"`
	P83097Map        UnitValue                                                            `json:"p83097_map"`
	P83097MapVirgin  UnitValue                                                            `json:"p83097_map_virgin"`
	P83103Map        UnitValue                                                            `json:"p83103_map"`
	P83103MapVirgin  UnitValue                                                            `json:"p83103_map_virgin"`
	P83118Map        UnitValue                                                            `json:"p83118_map"`
	P83118MapVirgin  UnitValue                                                            `json:"p83118_map_virgin"`
	P83119Map        UnitValue                                                            `json:"p83119_map"`
	P83119MapVirgin  UnitValue                                                            `json:"p83119_map_virgin"`
	P83120Map        UnitValue                                                            `json:"p83120_map"`
	P83120MapVirgin  UnitValue                                                            `json:"p83120_map_virgin"`
	P83121           Number                                                               `json:"p83121"`
	P83122           Number                                                               `json:"p83122"`
	MonthDataDayList []AppServiceGetHouseholdStoragePsReportMonthDataMonthDataDayListItem `json:"month_data_day_list"`
}

type AppServiceGetHouseholdStoragePsReportMonthDataMonthDataDayListItem struct {
	TimeStamp                string `json:"time_stamp"`
	DateId                   Number `json:"date_id"`
	PsId                     Number `json:"ps_id"`
	SelfConsumptionYield     Number `json:"self_consumption_yield"`
	SelfConsumptionYieldUnit string `json:"self_consumption_yield_unit"`
	Jthd                     Number `json:"jthd"`
	JthdUnit                 string `json:"jthd_unit"`
	Jtyd                     Number `json:"jtyd"`
	JtydUnit                 string `json:"jtyd_unit"`
	P83072                   Number `json:"p83072"`
	P83072Unit               string `json:"p83072_unit"`
	P83077                   Number `json:"p83077"`
	P83077Unit               string `json:"p83077_unit"`
	P83088                   Number `json:"p83088"`
	P83088Unit               string `json:"p83088_unit"`
	P83089                   Number `json:"p83089"`
	P83089Unit               string `json:"p83089_unit"`
	P83097                   Number `json:"p83097"`
	P83097Unit               string `json:"p83097_unit"`
	P83102                   Number `json:"p83102"`
	P83102Unit               string `json:"p83102_unit"`
	P83118                   Number `json:"p83118"`
	P83118Unit               string `json:"p83118_unit"`
	P83119                   Number `json:"p83119"`
	P83119Unit               string `json:"p83119_unit"`
	P83022                   Number `json:"p83022"`
	P83120                   Number `json:"p83120"`
	P83121                   Number `json:"p83121"`
	P83122                   Number `json:"p83122"`
}

type AppServiceGetHouseholdStoragePsReportOutput struct {
	ConnectType       string                                          `json:"connect_type"`
	HasAmmeter        Bool                                            `json:"has_ammeter"`
	IsHaveEsInverter  Bool                                            `json:"is_have_es_inverter"`
	IsTransformSystem Bool                                            `json:"is_transform_system"`
	DayData           *AppServiceGetHouseholdStoragePsReportDayData   `json:"day_data,omitempty"`
	MonthData         *AppServiceGetHouseholdStoragePsReportMonthData `json:"month_data,omitempty"`
	YearData          *AppServiceGetHouseholdStoragePsReportYearData  `json:"year_data,omitempty"`
	TotalData         *AppServiceGetHouseholdStoragePsReportTotalData `json:"total_data,omitempty"`
}

type AppServiceGetHouseholdStoragePsReportTotalData struct {
	JthdMap           UnitValue                                                             `json:"jthd_map"`
	JthdMapVirgin     UnitValue                                                             `json:"jthd_map_virgin"`
	JtydMap           UnitValue                                                             `json:"jtyd_map"`
	JtydMapVirgin     UnitValue                                                             `json:"jtyd_map_virgin"`
	ZfzyMap           UnitValue                                                             `json:"zfzy_map"`
	ZfzyMapVirgin     UnitValue                                                             `json:"zfzy_map_virgin"`
	ZjzzMap           UnitValue                                                             `json:"zjzz_map"`
	ZjzzMapVirgin     UnitValue                                                             `json:"zjzz_map_virgin"`
	P83075            UnitValue                                                             `json:"p83075_map"`
	P83075MapVirgin   UnitValue                                                             `json:"p83075_map_virgin"`
	P83094            UnitValue                                                             `json:"p83094_map"`
	P83094MapVirgin   UnitValue                                                             `json:"p83094_map_virgin"`
	P83095            UnitValue                                                             `json:"p83095_map"`
	P83095MapVirgin   UnitValue                                                             `json:"p83095_map_virgin"`
	P83105            UnitValue                                                             `json:"p83105_map"`
	P83105MapVirgin   UnitValue                                                             `json:"p83105_map_virgin"`
	P83107            UnitValue                                                             `json:"p83107_map"`
	P83107MapVirgin   UnitValue                                                             `json:"p83107_map_virgin"`
	P83123            UnitValue                                                             `json:"p83123_map"`
	P83123MapVirgin   UnitValue                                                             `json:"p83123_map_virgin"`
	P83124            UnitValue                                                             `json:"p83124_map"`
	P83124MapVirgin   UnitValue                                                             `json:"p83124_map_virgin"`
	P83127            UnitValue                                                             `json:"p83127_map"`
	P83127MapVirgin   UnitValue                                                             `json:"p83127_map_virgin"`
	P83125            Number                                                                `json:"p83125"`
	P83126            Number                                                                `json:"p83126"`
	TotalDataYearList []AppServiceGetHouseholdStoragePsReportTotalDataTotalDataYearListItem `json:"total_data_year_list"`
}

type AppServiceGetHouseholdStoragePsReportTotalDataTotalDataYearListItem struct {
	TimeStamp                string `json:"time_stamp"`
	DateId                   Number `json:"date_id"`
	PsId                     Number `json:"ps_id"`
	SelfConsumptionYield     Number `json:"self_consumption_yield"`
	SelfConsumptionYieldUnit string `json:"self_consumption_yield_unit"`
	Jthd                     Number `json:"jthd"`
	JthdUnit                 string `json:"jthd_unit"`
	Jtyd                     Number `json:"jtyd"`
	JtydUnit                 string `json:"jtyd_unit"`
	P83074                   Number `json:"p83074"`
	P83074Unit               string `json:"p83074_unit"`
	P83079                   Number `json:"p83079"`
	P83079Unit               string `json:"p83079_unit"`
	P83088                   Number `json:"p83088"`
	P83088Unit               string `json:"p83088_unit"`
	P83093                   Number `json:"p83093"`
	P83093Unit               string `json:"p83093_unit"`
	P83099                   Number `json:"p83099"`
	P83099Unit               string `json:"p83099_unit"`
	P83104                   Number `json:"p83104"`
	P83104Unit               string `json:"p83104_unit"`
	P83118                   Number `json:"p83118"`
	P83118Unit               string `json:"p83118_unit"`
	P83119                   Number `json:"p83119"`
	P83119Unit               string `json:"p83119_unit"`
	P83038                   Number `json:"p83038"`
	P83120                   Number `json:"p83120"`
	P83122                   Number `json:"p83122"`
}

type AppServiceGetHouseholdStoragePsReportYearData struct {
	JthdMap           UnitValue                                                            `json:"jthd_map"`
	JthdMapVirgin     UnitValue                                                            `json:"jthd_map_virgin"`
	JtydMap           UnitValue                                                            `json:"jtyd_map"`
	JtydMapVirgin     UnitValue                                                            `json:"jtyd_map_virgin"`
	ZfzyMap           UnitValue                                                            `json:"zfzy_map"`
	ZfzyMapVirgin     UnitValue                                                            `json:"zfzy_map_virgin"`
	ZjzzMap           UnitValue                                                            `json:"zjzz_map"`
	ZjzzMapVirgin     UnitValue                                                            `json:"zjzz_map_virgin"`
	P83074            UnitValue                                                            `json:"p83074_map"`
	P83074MapVirgin   UnitValue                                                            `json:"p83074_map_virgin"`
	P83079            UnitValue                                                            `json:"p83079_map"`
	P83079MapVirgin   UnitValue                                                            `json:"p83079_map_virgin"`
	P83088            UnitValue                                                            `json:"p83088_map"`
	P83088MapVirgin   UnitValue                                                            `json:"p83088_map_virgin"`
	P83093            UnitValue                                                            `json:"p83093_map"`
	P83093MapVirgin   UnitValue                                                            `json:"p83093_map_virgin"`
	P83097            UnitValue                                                            `json:"p83097_map"`
	P83097MapVirgin   UnitValue                                                            `json:"p83097_map_virgin"`
	P83104            UnitValue                                                            `json:"p83104_map"`
	P83104MapVirgin   UnitValue                                                            `json:"p83104_map_virgin"`
	P83118            UnitValue                                                            `json:"p83118_map"`
	P83118MapVirgin   UnitValue                                                            `json:"p83118_map_virgin"`
	P83119            UnitValue                                                            `json:"p83119_map"`
	P83119MapVirgin   UnitValue                                                            `json:"p83119_map_virgin"`
	P83120            UnitValue                                                            `json:"p83120_map"`
	P83120MapVirgin   UnitValue                                                            `json:"p83120_map_virgin"`
	P83121            Number                                                               `json:"p83121"`
	P83122            Number                                                               `json:"p83122"`
	YearDataMonthList []AppServiceGetHouseholdStoragePsReportYearDataYearDataMonthListItem `json:"year_data_month_list"`
}

type AppServiceGetHouseholdStoragePsReportYearDataYearDataMonthListItem struct {
	TimeStamp                string `json:"time_stamp"`
	DateId                   Number `json:"date_id"`
	PsId                     Number `json:"ps_id"`
	SelfConsumptionYield     Number `json:"self_consumption_yield"`
	SelfConsumptionYieldUnit string `json:"self_consumption_yield_unit"`
	Jthd                     Number `json:"jthd"`
	JthdUnit                 string `json:"jthd_unit"`
	Jtyd                     Number `json:"jtyd"`
	JtydUnit                 string `json:"jtyd_unit"`
	P83073                   Number `json:"p83073"`
	P83073Unit               string `json:"p83073_unit"`
	P83078                   Number `json:"p83078"`
	P83078Unit               string `json:"p83078_unit"`
	P83088                   Number `json:"p83088"`
	P83088Unit               string `json:"p83088_unit"`
	P83091                   Number `json:"p83091"`
	P83091Unit               string `json:"p83091_unit"`
	P83098                   Number `json:"p83098"`
	P83098Unit               string `json:"p83098_unit"`
	P83103                   Number `json:"p83103"`
	P83103Unit               string `json:"p83103_unit"`
	P83118                   Number `json:"p83118"`
	P83118Unit               string `json:"p83118_unit"`
	P83119                   Number `json:"p83119"`
	P83119Unit               string `json:"p83119_unit"`
	P83037                   Number `json:"p83037"`
	P83120                   Number `json:"p83120"`
	P83121                   Number `json:"p83121"`
	P83122                   Number `json:"p83122"`
}

type AppServiceGetIncomeSettingInfosInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetIncomeSettingInfosOutput struct {
	CodeType                    Number                                                          `json:"code_type"`
	EnvironmentPowerChargeList  []json.RawMessage                                               `json:"enviormentPowerChargeList"`
	ParamIncomeUnit             Number                                                          `json:"param_income_unit"`
	PowerElectricalChargeMap    AppServiceGetIncomeSettingInfosOutputPowerElectricalChargeMap   `json:"powerElectricalChargeMap"`
	PowerIntervalTimesChargeMap json.RawMessage                                                 `json:"powerIntevalTimesChargeMap"`
	PowerSelfUseTimesChargeMap  AppServiceGetIncomeSettingInfosOutputPowerSelfUseTimesChargeMap `json:"powerSelfUseTimesChargeMap"`
	PsId                        Number                                                          `json:"ps_id"`
}

type AppServiceGetIncomeSettingInfosOutputPowerElectricalChargeMap struct {
	CityAllowanceMoney     json.RawMessage `json:"city_allowance_money"`
	CodeType               Number          `json:"code_type"`
	CountyAllowanceMoney   json.RawMessage `json:"county_allowance_money"`
	DefaultCharge          Number          `json:"default_charge"`
	ElectricChargeId       Number          `json:"electric_charge_id"`
	EndTime                string          `json:"end_time"`
	IncomeStyle            json.RawMessage `json:"income_style"`
	IntervalTimeCharge     json.RawMessage `json:"interval_time_charge"`
	NationAllowanceMoney   json.RawMessage `json:"nation_allowance_money"`
	ParamIncomeUnit        Number          `json:"param_income_unit"`
	ProvinceAllowanceMoney json.RawMessage `json:"province_allowance_money"`
	PsId                   Number          `json:"ps_id"`
	StartTime              string          `json:"start_time"`
	UseSharpPeekValleyFlat json.RawMessage `json:"use_sharp_peek_valley_flat"`
	ValidFlag              Bool            `json:"valid_flag"`
}

type AppServiceGetIncomeSettingInfosOutputPowerSelfUseTimesChargeMap struct {
	DefaultCharge            Number `json:"default_charge"`
	EndTime                  string `json:"end_time"`
	IntervalTimeCharge       string `json:"interval_time_charge"`
	OnlineElectricityPercent Number `json:"online_electricity_percent"`
	PsId                     Number `json:"ps_id"`
	StartTime                string `json:"start_time"`
	UseElectricityDiscount   Number `json:"use_electricity_discount"`
}

type AppServiceGetInstallInfoListOutput = []AppServiceGetInstallInfoListOutputItem

type AppServiceGetInstallInfoListOutputItem struct {
	Installer      string   `json:"installer"`
	InstallerEmail string   `json:"installer_email"`
	InstallerPhone string   `json:"installer_phone"`
	OrgId          Number   `json:"org_id"`
	PsNames        []string `json:"ps_names"`
}

type AppServiceGetInstallerInfoByDealerOrgCodeOrIdInput struct {
	DealerOrgCode string `json:"dealer_org_code"`
	OrgId         Number `json:"org_id"`
}

type AppServiceGetInstallerInfoByDealerOrgCodeOrIdOutput struct {
	UserInfoList []AppServiceGetInstallerInfoByDealerOrgCodeOrIdOutputUserInfoListItem `json:"user_info_list"`
}

type AppServiceGetInstallerInfoByDealerOrgCodeOrIdOutputUserInfoListItem struct {
	DealerOrgCode     string          `json:"dealer_org_code"`
	Email             string          `json:"email"`
	Installer         string          `json:"installer"`
	InstallerEmail    string          `json:"installer_email"`
	InstallerPhone    string          `json:"installer_phone"`
	MobleTel          json.RawMessage `json:"moble_tel"`
	OrgId             Number          `json:"org_id"`
	OrgName           string          `json:"org_name"`
	UserId            Number          `json:"user_id"`
	UserName          string          `json:"user_name"`
	UserTelNationCode json.RawMessage `json:"user_tel_nation_code"`
}

type AppServiceGetInvertDataListOutput struct {
	TableList []json.RawMessage `json:"tableList"`
}

type AppServiceGetKpiInfoOutput struct {
	ActualEnergy             []Number  `json:"actual_energy"`
	ActualEnergyUnit         string    `json:"actual_energy_unit"`
	PlanEnergy               []Number  `json:"plan_energy"`
	PlanEnergyUnit           string    `json:"plan_energy_unit"`
	OrgName                  string    `json:"org_name"`
	PsCount                  Number    `json:"ps_count"`
	TotalCapacity            UnitValue `json:"total_capcity"`
	TotalDesignCapacity      UnitValue `json:"total_design_capacity"`
	P83024                   Number    `json:"p83024"`
	TodayEnergy              UnitValue `json:"today_energy"`
	MonthEnergy              UnitValue `json:"month_energy"`
	YearEnergy               UnitValue `json:"year_energy"`
	TotalEnergy              UnitValue `json:"total_energy"`
	ChargeTotalEnergy        Number    `json:"charge_total_energy"`
	ChargeTotalEnergyUnit    string    `json:"charge_total_energy_unit"`
	DisChargeTotalEnergy     Number    `json:"dis_charge_total_energy"`
	DisChargeTotalEnergyUnit string    `json:"dis_charge_total_energy_unit"`
	PercentPlanYear          Number    `json:"percent_plan_year"`
	PercentPlanMonth         Number    `json:"percent_plan_month"`
}

type AppServiceGetListMiFromHBaseInput struct {
	Table      string `json:"table"`
	PrimaryKey string `json:"primaryKey"`
}

type AppServiceGetModuleLogTaskListOutput struct {
	CurPage    Number                                             `json:"curPage"`
	IsMore     Bool                                               `json:"isMore"`
	PageList   []AppServiceGetModuleLogTaskListOutputPageListItem `json:"pageList"`
	RowCount   Number                                             `json:"rowCount"`
	Size       Number                                             `json:"size"`
	StartIndex Number                                             `json:"startIndex"`
	TotalPage  Number                                             `json:"totalPage"`
}

type AppServiceGetModuleLogTaskListOutputPageListItem struct {
	TaskId         Number `json:"task_id"`
	CreateTime     string `json:"create_time"`
	OverTime       string `json:"over_time"`
	UpdateTime     string `json:"update_time"`
	ExpireSecond   Number `json:"expire_second"`
	TaskName       string `json:"task_name"`
	CommandStatus  Number `json:"command_status"`
	CommandType    Number `json:"command_type"`
	BatchId        string `json:"batch_id"`
	Sn             string `json:"sn"`
	DeviceCode     Number `json:"device_code"`
	DeviceModel    string `json:"device_model"`
	DeviceModelId  string `json:"device_model_id"`
	LogType        Number `json:"log_type"`
	LoggerCode     Number `json:"logger_code"`
	OperateUserId  Number `json:"operate_user_id"`
	SetCancelNum   Bool   `json:"set_cancel_num"`
	SetFailNum     Bool   `json:"set_fail_num"`
	SetFinishNum   Bool   `json:"set_finish_num"`
	SetOvertimeNum Bool   `json:"set_overtime_num"`
	SetSuccessNum  Bool   `json:"set_success_num"`
	SetTotalNum    Bool   `json:"set_total_num"`
	Remark         string `json:"remark"`
}

type AppServiceGetOSSConfigOutput struct {
	AccessId       string `json:"accessid"`
	Dir            string `json:"dir"`
	Expire         Number `json:"expire"`
	Host           string `json:"host"`
	IsPrivateCloud Bool   `json:"is_private_cloud"`
	OssFileURL     string `json:"oss_file_url"`
	Policy         string `json:"policy"`
	SguZipDir      string `json:"sgu_zip_dir"`
	Signature      string `json:"signature"`
}

type AppServiceGetOrderDetailInput struct {
	OrderId string `json:"order_id"`
}

type AppServiceGetOrderStatisticsOutput struct {
	ProcessedCount  Number `json:"processed_count"`
	ProcessingCount Number `json:"processing_count"`
	UnProcessCount  Number `json:"un_process_count"`
}

type AppServiceGetOrgListByNameOutput = []AppServiceGetOrgListByNameOutputItem

type AppServiceGetOrgListByNameOutputItem struct {
	IsLeaf  Bool   `json:"is_leaf"`
	OrgId   Number `json:"org_id"`
	OrgName string `json:"org_name"`
}

type AppServiceGetOrgListByUserIdOutput struct {
	Depth Number            `json:"depth"`
	List  []json.RawMessage `json:"list"`
}

type AppServiceGetOrgListForUserOutput = []AppServiceGetOrgListForUserOutputItem

type AppServiceGetOrgListForUserOutputItem struct {
	GcjLatitude    Number          `json:"gcj_latitude"`
	GcjLongitude   Number          `json:"gcj_longitude"`
	Id             Number          `json:"id"`
	IsLeaf         Bool            `json:"is_leaf"`
	MapLevel       json.RawMessage `json:"map_level"`
	OrgId          Number          `json:"org_id"`
	OrgIndexCode   string          `json:"org_index_code"`
	OrgIsShow      Number          `json:"org_is_show"`
	OrgLevel       Number          `json:"org_level"`
	OrgName        string          `json:"org_name"`
	SizeChild      Number          `json:"size_child"`
	UpOrgId        Number          `json:"up_org_id"`
	Wgs84Latitude  Number          `json:"wgs84_latitude"`
	Wgs84Longitude Number          `json:"wgs84_longitude"`
}

type AppServiceGetOssObjectStreamOutput struct {
	Inputstream string `json:"inputstream"`
}

type AppServiceGetOwnerFaultConfigListOutput struct {
	PageList []AppServiceGetOwnerFaultConfigListOutputPageListItem `json:"pageList"`
	RowCount Number                                                `json:"rowCount"`
}

type AppServiceGetOwnerFaultConfigListOutputPageListItem struct {
	FaultTypeId          Number `json:"fault_type_id"`
	FaultTypeCode        Number `json:"fault_type_code"`
	FaultTypeCodeName    string `json:"fault_type_code_name"`
	FaultLevel           Number `json:"fault_level"`
	FaultType            Number `json:"fault_type"`
	DeviceType           Number `json:"device_type"`
	DeviceTypeName       string `json:"device_type_name"`
	DevFaultTypeCode     string `json:"dev_fault_type_code"`
	NewFaultTypeCode     Number `json:"new_fault_type_code"`
	IsAllowOwnerView     Bool   `json:"is_allow_owner_view"`
	IsAllowUserAdd       Bool   `json:"is_allow_user_add"`
	IsSupportFaultRecord Bool   `json:"is_support_fault_record"`
}

type AppServiceGetPListinfoFromMysqlInput struct {
	PsIds []Number `json:"psIds"`
}

type AppServiceGetPListinfoFromMysqlOutput struct {
	NowCapacity   AppServiceGetPListinfoFromMysqlOutputNowCapacity   `json:"nowCapacity"`
	TodayPower    AppServiceGetPListinfoFromMysqlOutputTodayPower    `json:"todayPower"`
	TotalCapacity AppServiceGetPListinfoFromMysqlOutputTotalCapacity `json:"totalCapacity"`
	TotalPower    AppServiceGetPListinfoFromMysqlOutputTotalPower    `json:"totalPower"`
	TotalStation  Number                                             `json:"totalStation"`
}

type AppServiceGetPListinfoFromMysqlOutputNowCapacity struct {
	Unit  string `json:"unit"`
	Value Number `json:"value"`
}

type AppServiceGetPListinfoFromMysqlOutputTodayPower struct {
	Unit  string `json:"unit"`
	Value Number `json:"value"`
}

type AppServiceGetPListinfoFromMysqlOutputTotalCapacity struct {
	Unit  string `json:"unit"`
	Value Number `json:"value"`
}

type AppServiceGetPListinfoFromMysqlOutputTotalPower struct {
	Unit  string `json:"unit"`
	Value Number `json:"value"`
}

type AppServiceGetParamSetTemplatePointInfoInput struct {
	UuidList string `json:"uuid_list"`
	SetType  string `json:"set_type"`
}

type AppServiceGetPhotoInfoOutput struct {
	PhotoInf []json.RawMessage `json:"photoInf"`
}

type AppServiceGetPlantReportPDFListInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetPowerChargeSettingInfoInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetPowerChargeSettingInfoOutput struct {
	ParamIncomeUnit            Number                                                              `json:"param_income_unit"`
	ParamIncomeUnitName        string                                                              `json:"param_income_unit_name"`
	PowerElectricalChargeMap   AppServiceGetPowerChargeSettingInfoOutputPowerElectricalChargeMap   `json:"powerElectricalChargeMap"`
	PowerSelfUseTimesChargeMap AppServiceGetPowerChargeSettingInfoOutputPowerSelfUseTimesChargeMap `json:"powerSelfUseTimesChargeMap"`
	PsId                       Number                                                              `json:"ps_id"`
}

type AppServiceGetPowerChargeSettingInfoOutputPowerElectricalChargeMap struct {
	DefaultCharge      Number          `json:"default_charge"`
	IntervalTimeCharge json.RawMessage `json:"interval_time_charge"`
}

type AppServiceGetPowerChargeSettingInfoOutputPowerSelfUseTimesChargeMap struct {
	DefaultCharge      Number `json:"default_charge"`
	IntervalTimeCharge string `json:"interval_time_charge"`
}

type AppServiceGetPowerDeviceModelTechListInput struct {
	DeviceType Number `json:"device_type"`
}

type AppServiceGetPowerDeviceModelTechListOutput = []AppServiceGetPowerDeviceModelTechListOutputItem

type AppServiceGetPowerDeviceModelTechListOutputItem struct {
	CodeId          Number          `json:"code_id"`
	CodeName        string          `json:"code_name"`
	CodeValue       string          `json:"code_value"`
	DefaultValue    json.RawMessage `json:"default_value"`
	TechDescription string          `json:"tech_description"`
}

type AppServiceGetPowerDeviceModelTreeInput struct {
	Id string `json:"id"`
}

type AppServiceGetPowerDevicePointInfoInput struct {
	Id Number `json:"id"`
}

type AppServiceGetPowerDevicePointInfoOutput struct {
	DeviceType    Number `json:"device_type"`
	Id            Number `json:"id"`
	Period        Number `json:"period"`
	PointId       Number `json:"point_id"`
	PointName     string `json:"point_name"`
	ShowPointName string `json:"show_point_name"`
	TranslationId Number `json:"translation_id"`
}

type AppServiceGetPowerDevicePointNamesInput struct {
	DeviceType Number `json:"device_type"`
}

type AppServiceGetPowerDevicePointNamesOutput = []AppServiceGetPowerDevicePointNamesPoint

type AppServiceGetPowerDevicePointNamesPoint struct {
	PointId      Number `json:"point_id"`
	PointName    string `json:"point_name"`
	PointCalType Number `json:"point_cal_type"`
}

type AppServiceGetPowerDeviceSetTaskDetailListInput struct {
	QueryType string `json:"query_type"`
	TaskId    string `json:"task_id"`
	Uuid      Number `json:"uuid"`
}

type AppServiceGetPowerDeviceSetTaskDetailListOutput struct {
	DeviceList     []AppServiceGetPowerDeviceSetTaskDetailListOutputDeviceListItem     `json:"device_list"`
	PageList       []AppServiceGetPowerDeviceSetTaskDetailListOutputPageListItem       `json:"pageList"`
	PsNameInfoList []AppServiceGetPowerDeviceSetTaskDetailListOutputPsNameInfoListItem `json:"ps_name_info_list"`
	RowCount       Number                                                              `json:"rowCount"`
}

type AppServiceGetPowerDeviceSetTaskDetailListOutputDeviceListItem struct {
	ChannelId       Number `json:"chnnl_id"`
	CountryId       Number `json:"country_id"`
	DataFlagDetail  Number `json:"data_flag_detail"`
	DeviceArea      string `json:"device_area"`
	DeviceAreaName  string `json:"device_area_name"`
	DeviceModel     string `json:"device_model"`
	DeviceModelCode string `json:"device_model_code"`
	DeviceModelId   Number `json:"device_model_id"`
	DeviceName      string `json:"device_name"`
	DeviceProSn     string `json:"device_pro_sn"`
	DeviceType      Number `json:"device_type"`
	GridTypeId      Number `json:"grid_type_id"`
	PsName          string `json:"ps_name"`
	PsShortName     string `json:"ps_short_name"`
	Sn              string `json:"sn"`
	IsHaveversion   Bool   `json:"is_haveversion"`
	BatVersion      string `json:"bat_version"`
	LcdVersion      string `json:"lcd_version"`
	MachineVersion  string `json:"machine_version"`
	MdspVersion     string `json:"mdsp_version"`
	SdspVersion     string `json:"sdsp_version"`
	Version1        string `json:"version1"`
	Version2        string `json:"version2"`
	Version3        string `json:"version3"`
	Version4        string `json:"version4"`
	Version5        string `json:"version5"`
	Version6        string `json:"version6"`
	Version7        string `json:"version7"`
	Version8        string `json:"version8"`
	Version9        string `json:"version9"`
	Version10       string `json:"version10"`
	Version11       string `json:"version11"`
	Version12       string `json:"version12"`
}

type AppServiceGetPowerDeviceSetTaskDetailListOutputPageListItem struct {
	PsId                  Number `json:"ps_id"`
	PsName                string `json:"ps_name"`
	ChannelId             Number `json:"chnnl_id"`
	DeviceType            Number `json:"device_type"`
	Sn                    string `json:"sn"`
	PointId               Number `json:"point_id"`
	PointIdType           Number `json:"point_id_type"`
	PointName             string `json:"point_name"`
	Unit                  string `json:"unit"`
	CommandStatus         Number `json:"command_status"`
	CountryId             Number `json:"country_id"`
	CreateTime            string `json:"create_time"`
	DataFlagDetail        Number `json:"data_flag_detail"`
	DeviceArea            string `json:"device_area"`
	DeviceAreaName        string `json:"device_area_name"`
	DeviceModel           string `json:"device_model"`
	DeviceModelCode       string `json:"device_model_code"`
	DeviceModelId         Number `json:"device_model_id"`
	DeviceName            string `json:"device_name"`
	DeviceProSn           string `json:"device_pro_sn"`
	DeviceUUID            Number `json:"device_uuid"`
	GridTypeId            Number `json:"grid_type_id"`
	ModbusAddress         string `json:"modbus_address"`
	Module                Number `json:"module"`
	PsShortName           string `json:"ps_short_name"`
	ReturnValue           string `json:"return_value"`
	SetPrecision          string `json:"set_precision"`
	SetValName            string `json:"set_val_name"`
	SetValNameVal         string `json:"set_val_name_val"`
	SetValue              string `json:"set_value"`
	TaskDetailCommandType string `json:"task_detail_command_type"`
	TaskDetailId          Number `json:"task_detail_id"`
	TaskId                Number `json:"task_id"`
	TaskType              Number `json:"task_type"`
	UpdateTime            string `json:"update_time"`
	ValType               string `json:"val_type"`
	IsHaveversion         Bool   `json:"is_haveversion"`
	BatVersion            string `json:"bat_version"`
	LcdVersion            string `json:"lcd_version"`
	MachineVersion        string `json:"machine_version"`
	MdspVersion           string `json:"mdsp_version"`
	SdspVersion           string `json:"sdsp_version"`
	Version1              string `json:"version1"`
	Version2              string `json:"version2"`
	Version3              string `json:"version3"`
	Version4              string `json:"version4"`
	Version5              string `json:"version5"`
	Version6              string `json:"version6"`
	Version7              string `json:"version7"`
	Version8              string `json:"version8"`
	Version9              string `json:"version9"`
	Version10             string `json:"version10"`
	Version11             string `json:"version11"`
	Version12             string `json:"version12"`
}

type AppServiceGetPowerDeviceSetTaskDetailListOutputPsNameInfoListItem struct {
	PsId        Number `json:"ps_id"`
	PsName      string `json:"ps_name"`
	PsShortName string `json:"ps_short_name"`
}

type AppServiceGetPowerDeviceSetTaskListInput struct {
	Size    Number `json:"size"`
	CurPage Number `json:"curPage"`
}

type AppServiceGetPowerDeviceSetTaskListOutput struct {
	PageList []AppServiceGetPowerDeviceSetTaskListOutputPageListItem `json:"pageList"`
	RowCount Number                                                  `json:"rowCount"`
}

type AppServiceGetPowerDeviceSetTaskListOutputPageListItem struct {
	TaskId               Number          `json:"task_id"`
	TaskType             Number          `json:"task_type"`
	TaskName             string          `json:"task_name"`
	UUID                 Number          `json:"uuid"`
	PsId                 Number          `json:"ps_id"`
	UserEnglishName      json.RawMessage `json:"user_english_name"`
	UserName             string          `json:"user_name"`
	OperateUserId        Number          `json:"operate_user_id"`
	CommandStatus        Number          `json:"command_status"`
	CommandType          Number          `json:"command_type"`
	CreateTime           string          `json:"create_time"`
	UpdateTime           string          `json:"update_time"`
	OverTime             string          `json:"over_time"`
	SetCancelNum         Number          `json:"set_cancel_num"`
	SetFailNum           Number          `json:"set_fail_num"`
	SetFinishNum         Number          `json:"set_finish_num"`
	SetOvertimeNum       Number          `json:"set_overtime_num"`
	SetSuccessNum        Number          `json:"set_success_num"`
	SetTotalNum          Number          `json:"set_total_num"`
	SweepDevParamSetType Number          `json:"sweep_dev_param_set_type"`
	TemplateType         Number          `json:"template_type"`
}

type AppServiceGetPowerSettingChargesOutput struct {
	CurrencyTypeList   []AppServiceGetPowerSettingChargesOutputCurrencyTypeListItem `json:"currencyTypeList"`
	PowerChargeDataMap json.RawMessage                                              `json:"powerChargeDataMap"`
}

type AppServiceGetPowerSettingChargesOutputCurrencyTypeListItem struct {
	CodeName  string `json:"code_name"`
	CodeValue string `json:"code_value"`
}

type AppServiceGetPowerStationBasicInfoInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetPowerStationBasicInfoOutput struct {
	AreaId            json.RawMessage `json:"area_id"`
	ConnectType       Number          `json:"connect_type"`
	County            json.RawMessage `json:"county"`
	CountyCode        json.RawMessage `json:"county_code"`
	DesignCapacity    Number          `json:"design_capacity"`
	Email             string          `json:"email"`
	EnergyScheme      json.RawMessage `json:"energy_scheme"`
	ExpectInstallDate string          `json:"expect_install_date"`
	FaultSendType     json.RawMessage `json:"fault_send_type"`
	GcjLatitude       Number          `json:"gcj_latitude"`
	GcjLongitude      Number          `json:"gcj_longitude"`
	Latitude          Number          `json:"latitude"`
	Longitude         Number          `json:"longitude"`
	Name              json.RawMessage `json:"name"`
	NameCode          json.RawMessage `json:"name_code"`
	Nation            json.RawMessage `json:"nation"`
	NationCode        json.RawMessage `json:"nation_code"`
	ParamIncome       Number          `json:"param_income"`
	Prov              json.RawMessage `json:"prov"`
	ProvCode          json.RawMessage `json:"prov_code"`
	PsBuildDate       string          `json:"ps_build_date"`
	PsCountryId       Number          `json:"ps_country_id"`
	PsDesc            json.RawMessage `json:"ps_desc"`
	PsHolder          string          `json:"ps_holder"`
	PsId              Number          `json:"ps_id"`
	PsLocation        string          `json:"ps_location"`
	PsName            string          `json:"ps_name"`
	PsType            Number          `json:"ps_type"`
	RecordCreateTime  string          `json:"recore_create_time"`
	ReportType        json.RawMessage `json:"report_type"`
	ShippingAddress   string          `json:"shipping_address"`
	ShippingZipCode   string          `json:"shipping_zip_code"`
	TimeZoneId        Number          `json:"time_zone_id"`
	ValidFlag         Bool            `json:"valid_flag"`
	Village           json.RawMessage `json:"village"`
	VillageCode       json.RawMessage `json:"village_code"`
	WgsLatitude       Number          `json:"wgs_latitude"`
	WgsLongitude      Number          `json:"wgs_longitude"`
	ZipCode           string          `json:"zip_code"`
}

type AppServiceGetPowerStationDataInput struct {
	PsId     Number `json:"ps_id"`
	DateId   string `json:"date_id"`
	DateType string `json:"date_type"`
}

type AppServiceGetPowerStationDataOutput struct {
	DayPowerQuantityTotal UnitValue `json:"day_power_quantity_total"`
	DayTotalProfit        UnitValue `json:"day_total_profit"`
	P34048List            []Number  `json:"p34048List"`
	P34048Unit            string    `json:"p34048_unit"`
	P83012List            []Number  `json:"p83012List"`
	P83012Unit            string    `json:"p83012_unit"`
	P83033List            []Number  `json:"p83033List"`
	P83033Unit            string    `json:"p83033_unit"`
	P83106List            []Number  `json:"p83106List"`
	P83106Unit            string    `json:"p83106_unit"`
	P83022List            []Number  `json:"p83022List"`
	P83022Unit            string    `json:"p83022_unit"`
	P83118List            []Number  `json:"p83118List"`
	P83118Unit            string    `json:"p83118_unit"`
}

type AppServiceGetPowerStationForHouseholdInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetPowerStationForHouseholdOutput struct {
	Images                CommonPowerStationImages `json:"images"`
	PsDirectOrgList       CommonPsDirectOrgList    `json:"ps_direct_org_list"`
	PsOrgInfo             CommonPsOrgInfo          `json:"ps_org_info"`
	SelectedOrgList       CommonSelectedOrgList    `json:"selectedOrgList"`
	SnDetailList          CommonSnDetailList       `json:"sn_detail_list"`
	LbsAreaCode           string                   `json:"LbsAreaCode"`
	LbsCountry            string                   `json:"LbsCountry"`
	AccessType            json.RawMessage          `json:"access_type"`
	AreaId                json.RawMessage          `json:"area_id"`
	ArrearsStatus         Number                   `json:"arrears_status"`
	BatteryType           Number                   `json:"battery_type"`
	CityCode              string                   `json:"city_code"`
	CityName              string                   `json:"city_name"`
	ComponentArea         json.RawMessage          `json:"component_area"`
	ComponentStatus       Number                   `json:"component_status"`
	ConnectType           Number                   `json:"connect_type"`
	ConnectTypeDesc       string                   `json:"connect_type_desc"`
	ContactName           string                   `json:"contact_name"`
	CountryId             Number                   `json:"country_id"`
	Description           string                   `json:"description"`
	DesignCapacity        Number                   `json:"design_capacity"`
	DesignCapacityBattery Number                   `json:"design_capacity_battery"`
	DistrictCode          string                   `json:"district_code"`
	DistrictName          string                   `json:"district_name"`
	DivisionCode          string                   `json:"division_code"`
	Email                 string                   `json:"email"`
	EnergyScheme          json.RawMessage          `json:"energy_scheme"`
	ExpectInstallDate     string                   `json:"expect_install_date"`
	GcjLatitude           Number                   `json:"gcj_latitude"`
	GcjLongitude          Number                   `json:"gcj_longitude"`
	GprsLatitude          Number                   `json:"gprs_latitude"`
	GprsLongitude         Number                   `json:"gprs_longitude"`
	GridLevel             json.RawMessage          `json:"grid_level"`
	InstallDate           string                   `json:"install_date"`
	InstallDateZone       string                   `json:"install_date_zone"`
	InverterCount         Number                   `json:"inverter_count"`
	InvestmentType        Number                   `json:"investment_type"`
	InvestmentTypeDesc    string                   `json:"investment_type_desc"`
	IsAgreeGdpr           Bool                     `json:"is_agree_gdpr"`
	IsGdpr                Bool                     `json:"is_gdpr"`
	IsNewVersion          Bool                     `json:"is_new_version"`
	IsOpenProtocol        Bool                     `json:"is_open_protocol"`
	IsPsCreateUser        Bool                     `json:"is_ps_create_user"`
	IsPsOwner             Bool                     `json:"is_ps_owner"`
	IsReceiveNotice       Bool                     `json:"is_receive_notice"`
	IsSharePosition       Bool                     `json:"is_share_position"`
	IsValidMobileEmail    Bool                     `json:"is_valid_mobile_email"`
	Latitude              Number                   `json:"latitude"`
	Longitude             Number                   `json:"longitude"`
	MapLatitude           Number                   `json:"map_latitude"`
	MapLongitude          Number                   `json:"map_longitude"`
	MlpeFlag              Bool                     `json:"mlpe_flag"`
	MobileTel             string                   `json:"moble_tel"`
	MobileTelBak          string                   `json:"moble_tel_bak"`
	ModuleModelId         json.RawMessage          `json:"module_model_id"`
	ModuleModelName       string                   `json:"module_model_name"`
	Nmi                   string                   `json:"nmi"`
	OperationBusName      string                   `json:"operation_bus_name"`
	OrgIndexCode          []string                 `json:"org_index_code"`
	OwnerContact          string                   `json:"owner_contact"`
	ParamIncomeUnit       Number                   `json:"param_income_unit"`
	ParamIncomeUnitName   string                   `json:"param_income_unit_name"`
	ProvinceCode          string                   `json:"province_code"`
	ProvinceName          string                   `json:"province_name"`
	PsBuildDate           string                   `json:"ps_build_date"`
	PsCountryId           Number                   `json:"ps_country_id"`
	PsCreateUserId        Number                   `json:"ps_create_user_id"`
	PsCurrentTimeZone     string                   `json:"ps_current_time_zone"`
	PsHolder              string                   `json:"ps_holder"`
	PsId                  Number                   `json:"ps_id"`
	PsInstalledPower      Number                   `json:"ps_installed_power"`
	PsKey                 string                   `json:"ps_key"`
	PsLocation            string                   `json:"ps_location"`
	PsName                string                   `json:"ps_name"`
	PsPrice               Number                   `json:"ps_price"`
	PsPriceKwh            Number                   `json:"ps_price_kwh"`
	PsType                Number                   `json:"ps_type"`
	PsTypeDesc            string                   `json:"ps_type_desc"`
	PsTypeName            string                   `json:"ps_type_name"`
	PsUserId              Number                   `json:"ps_user_id"`
	RecordCreateTime      string                   `json:"recore_create_time"`
	SafeStartDate         string                   `json:"safe_start_date"`
	SetUserOrg            Number                   `json:"set_user_org"`
	ShareType             Number                   `json:"share_type"`
	ShareUserType         json.RawMessage          `json:"share_user_type"`
	ShippingAddress       string                   `json:"shipping_address"`
	ShippingZipCode       string                   `json:"shipping_zip_code"`
	Sn                    string                   `json:"sn"`
	SummerTimeState       Bool                     `json:"summer_time_state"`
	SummerTimeZone        string                   `json:"summer_time_zone"`
	SummerTimeZoneId      Number                   `json:"summer_time_zone_id"`
	TimeZoneId            Number                   `json:"time_zone_id"`
	Timezone              string                   `json:"timezone"`
	UserAccount           string                   `json:"user_account"`
	UserCapacityStatus    Number                   `json:"user_capacity_status"`
	UserEnglishName       string                   `json:"user_english_name"`
	UserLanguage          string                   `json:"user_language"`
	UserMobileTel         string                   `json:"user_moble_tel"`
	UserName              string                   `json:"user_name"`
	UserTelNationCode     string                   `json:"user_tel_nation_code"`
	ValidFlag             Bool                     `json:"valid_flag"`
	WgsLatitude           Number                   `json:"wgs_latitude"`
	WgsLongitude          Number                   `json:"wgs_longitude"`
	ZipCode               string                   `json:"zip_code"`
}

type AppServiceGetPowerStationInfoInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetPowerStationInfoOutput struct {
	ParamIncome          Number                                                    `json:"param_income"`
	RemindType           json.RawMessage                                           `json:"remindType"`
	PowerStationMap      AppServiceGetPowerStationInfoOutputPowerStationMap        `json:"powerStationMap"`
	InstallProviderInfo  AppServiceGetPowerStationInfoOutputInstallProviderInfo    `json:"installProviderInfo"`
	PowerChargeDataMap   AppServiceGetPowerStationInfoOutputPowerChargeDataMap     `json:"powerChargeDataMap"`
	SysTimeZones         []AppServiceGetPowerStationInfoOutputSysTimeZonesItem     `json:"sysTimeZones"`
	PowerPictureList     []AppServiceGetPowerStationInfoOutputPowerPictureListItem `json:"powerPictureList"`
	SendReportConfigList []string                                                  `json:"sendReportConfigList"`
	CurrencyTypeList     []AppServiceGetPowerStationInfoOutputCurrencyTypeListItem `json:"currencyTypeList"`
	ParallelTypes        []AppServiceGetPowerStationInfoOutputParallelTypesItem    `json:"parallelTypes"`
	StatusList           []AppServiceGetPowerStationInfoOutputStatusListItem       `json:"statusList"`
}

type AppServiceGetPowerStationInfoOutputCurrencyTypeListItem struct {
	CodeName  string `json:"code_name"`
	CodeValue Number `json:"code_value"`
}

type AppServiceGetPowerStationInfoOutputInstallProviderInfo struct {
	Installer      string          `json:"installer"`
	InstallerEmail string          `json:"installer_email"`
	InstallerPhone string          `json:"installer_phone"`
	OrgURL         json.RawMessage `json:"org_url"`
	UpOrgId        Number          `json:"up_org_id"`
}

type AppServiceGetPowerStationInfoOutputParallelTypesItem struct {
	CodeName  string `json:"code_name"`
	CodeValue Number `json:"code_value"`
}

type AppServiceGetPowerStationInfoOutputPowerChargeDataMap struct {
	CodeType            Number          `json:"code_type"`
	DefaultCharge       Number          `json:"default_charge"`
	ElectricChargeId    Number          `json:"electric_charge_id"`
	EndTime             string          `json:"end_time"`
	IntervalTimeCharge  json.RawMessage `json:"interval_time_charge"`
	ParamIncomeUnitName string          `json:"param_income_unit_name"`
	StartTime           string          `json:"start_time"`
}

type AppServiceGetPowerStationInfoOutputPowerPictureListItem struct {
	PicID       Number          `json:"pic_id"`
	PicLanguage Number          `json:"pic_language"`
	PicType     Number          `json:"pic_type"`
	PictureName string          `json:"picture_name"`
	PictureURL  string          `json:"picture_url"`
	PsUnitUUID  json.RawMessage `json:"ps_unit_uuid"`
}

type AppServiceGetPowerStationInfoOutputPowerStationMap struct {
	AreaId            json.RawMessage `json:"area_id"`
	ConnectType       Number          `json:"connect_type"`
	County            json.RawMessage `json:"county"`
	CountyCode        json.RawMessage `json:"county_code"`
	DesignCapacity2   Number          `json:"designCapacity"`
	DesignCapacity    Number          `json:"design_capacity"`
	Email             string          `json:"email"`
	EnergyScheme      json.RawMessage `json:"energy_scheme"`
	ExpectInstallDate string          `json:"expect_install_date"`
	FaultSendType     json.RawMessage `json:"fault_send_type"`
	GcjLatitude       Number          `json:"gcj_latitude"`
	GcjLongitude      Number          `json:"gcj_longitude"`
	Latitude          Number          `json:"latitude"`
	Longitude         Number          `json:"longitude"`
	Name              json.RawMessage `json:"name"`
	NameCode          json.RawMessage `json:"name_code"`
	Nation            json.RawMessage `json:"nation"`
	NationCode        json.RawMessage `json:"nation_code"`
	ParamIncome       Number          `json:"param_income"`
	Prov              json.RawMessage `json:"prov"`
	ProvCode          json.RawMessage `json:"prov_code"`
	PsBuildDate       string          `json:"ps_build_date"`
	PsCountryId       Number          `json:"ps_country_id"`
	PsDesc            json.RawMessage `json:"ps_desc"`
	PsHolder          string          `json:"ps_holder"`
	PsId              Number          `json:"ps_id"`
	PsLocation        string          `json:"ps_location"`
	PsName            string          `json:"ps_name"`
	PsType            Number          `json:"ps_type"`
	RecordCreateTime  string          `json:"recore_create_time"`
	ReportType        json.RawMessage `json:"report_type"`
	ShippingAddress   string          `json:"shipping_address"`
	ShippingZipCode   string          `json:"shipping_zip_code"`
	TimeZoneId        Number          `json:"time_zone_id"`
	ValidFlag         Bool            `json:"valid_flag"`
	Village           json.RawMessage `json:"village"`
	VillageCode       json.RawMessage `json:"village_code"`
	WgsLatitude       Number          `json:"wgs_latitude"`
	WgsLongitude      Number          `json:"wgs_longitude"`
	ZipCode           string          `json:"zip_code"`
}

type AppServiceGetPowerStationInfoOutputStatusListItem struct {
	CodeName  string `json:"code_name"`
	CodeValue Number `json:"code_value"`
}

type AppServiceGetPowerStationInfoOutputSysTimeZonesItem struct {
	Id           Number `json:"id"`
	TimezoneName string `json:"timezone_name"`
	TimezoneUtc  string `json:"timezone_utc"`
}

type AppServiceGetPowerStatisticsInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetPowerStatisticsOutput struct {
	City           string    `json:"city"`
	PsName         string    `json:"ps_name"`
	PsShortName    string    `json:"ps_short_name"`
	Status1        Number    `json:"status1"`
	Status2        Number    `json:"status2"`
	Status3        Number    `json:"status3"`
	DayPower       UnitValue `json:"dayPower"`
	DesignCapacity UnitValue `json:"design_capacity"`
	PRVlaue        Number    `json:"PRVlaue"`
	EqVlaue        Number    `json:"eqVlaue"`
	NowCapacity    UnitValue `json:"nowCapacity"`
}

type AppServiceGetPowerTrendDayDataInput struct {
	BeginTime2 string `json:"beginTime"`
	EndTime2   string `json:"endTime"`
}

type AppServiceGetPsDataSupplementTaskListOutput struct {
	PageList json.RawMessage `json:"pageList"`
	RowCount Number          `json:"rowCount"`
}

type AppServiceGetPsDetailForSinglePageInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetPsDetailForSinglePageOutput struct {
	Co2Reduce         AppServiceGetPsDetailForSinglePageOutputCo2Reduce         `json:"co2_reduce"`
	CoalReduce        AppServiceGetPsDetailForSinglePageOutputCoalReduce        `json:"coal_reduce"`
	CoalReduceTotal   AppServiceGetPsDetailForSinglePageOutputCoalReduceTotal   `json:"coal_reduce_total"`
	CurrPower         AppServiceGetPsDetailForSinglePageOutputCurrPower         `json:"curr_power"`
	DesignCapacity    AppServiceGetPsDetailForSinglePageOutputDesignCapacity    `json:"design_capacity"`
	P83023            string                                                    `json:"p83023"`
	TodayEnergy       AppServiceGetPsDetailForSinglePageOutputTodayEnergy       `json:"today_energy"`
	TodayEnergyVirgin AppServiceGetPsDetailForSinglePageOutputTodayEnergyVirgin `json:"today_energy_virgin"`
	TotalEnergy       AppServiceGetPsDetailForSinglePageOutputTotalEnergy       `json:"total_energy"`
	TotalEnergyVirgin AppServiceGetPsDetailForSinglePageOutputTotalEnergyVirgin `json:"total_energy_virgin"`
	TreeReduce        AppServiceGetPsDetailForSinglePageOutputTreeReduce        `json:"tree_reduce"`
}

type AppServiceGetPsDetailForSinglePageOutputCo2Reduce struct {
	Unit  string `json:"unit"`
	Value string `json:"value"`
}

type AppServiceGetPsDetailForSinglePageOutputCoalReduce struct {
	Unit  string `json:"unit"`
	Value string `json:"value"`
}

type AppServiceGetPsDetailForSinglePageOutputCoalReduceTotal struct {
	Unit  string `json:"unit"`
	Value string `json:"value"`
}

type AppServiceGetPsDetailForSinglePageOutputCurrPower struct {
	Unit  string `json:"unit"`
	Value string `json:"value"`
}

type AppServiceGetPsDetailForSinglePageOutputDesignCapacity struct {
	Unit  string `json:"unit"`
	Value string `json:"value"`
}

type AppServiceGetPsDetailForSinglePageOutputTodayEnergy struct {
	Unit  string `json:"unit"`
	Value string `json:"value"`
}

type AppServiceGetPsDetailForSinglePageOutputTodayEnergyVirgin struct {
	Unit  string `json:"unit"`
	Value string `json:"value"`
}

type AppServiceGetPsDetailForSinglePageOutputTotalEnergy struct {
	Unit  string `json:"unit"`
	Value string `json:"value"`
}

type AppServiceGetPsDetailForSinglePageOutputTotalEnergyVirgin struct {
	Unit  string `json:"unit"`
	Value string `json:"value"`
}

type AppServiceGetPsDetailForSinglePageOutputTreeReduce struct {
	Unit  string `json:"unit"`
	Value string `json:"value"`
}

type AppServiceGetPsDetailInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetPsDetailOutput struct {
	ActualEnergy                  []Number                                             `json:"actual_energy"`
	PlanEnergy                    []Number                                             `json:"plan_energy"`
	BuildDate                     string                                               `json:"build_date"`
	DataLastUpdateTime            string                                               `json:"data_last_update_time"`
	ExpectInstallDate             string                                               `json:"expect_install_date"`
	InstallDate                   string                                               `json:"install_date"`
	RecordCreateTime              string                                               `json:"recore_create_time"`
	SafeStartDate                 string                                               `json:"safe_start_date"`
	ActualEnergyUnit              string                                               `json:"actual_energy_unit"`
	AlarmCount                    Number                                               `json:"alarm_count"`
	AreaId                        json.RawMessage                                      `json:"area_id"`
	AreaType                      Number                                               `json:"area_type"`
	Co2Reduce                     UnitValue                                            `json:"co2_reduce"`
	Co2ReduceTotal                UnitValue                                            `json:"co2_reduce_total"`
	CoalReduce                    UnitValue                                            `json:"coal_reduce"`
	CoalReduceTotal               UnitValue                                            `json:"coal_reduce_total"`
	ConnectGrid                   string                                               `json:"connect_grid"`
	ConnectType                   Number                                               `json:"connect_type"`
	ContactPerson                 string                                               `json:"contact_person"`
	CurrPower                     UnitValue                                            `json:"curr_power"`
	DayEqHours                    Number                                               `json:"day_eq_hours"`
	Description                   json.RawMessage                                      `json:"description"`
	DesignCapacity                UnitValue                                            `json:"design_capacity"`
	DesignCapacityBattery         UnitValue                                            `json:"design_capacity_battery"`
	DiagramURL                    string                                               `json:"diagram_url"`
	EnergyScheme                  json.RawMessage                                      `json:"energy_scheme"`
	FaultCount                    Number                                               `json:"fault_count"`
	FaultSendType                 string                                               `json:"fault_send_type"`
	GcjLatitude                   Number                                               `json:"gcj_latitude"`
	GcjLongitude                  Number                                               `json:"gcj_longitude"`
	GprsLatitude                  Number                                               `json:"gprs_latitude"`
	GprsLongitude                 Number                                               `json:"gprs_longitude"`
	HasAmmeter                    Bool                                                 `json:"has_ammeter"`
	InstallerPsFaultStatus        Number                                               `json:"installer_ps_fault_status"`
	IsHaveEsInverter              Bool                                                 `json:"is_have_es_inverter"`
	IsTransformSystem             Bool                                                 `json:"is_transform_system"`
	IsTuv                         Bool                                                 `json:"is_tuv"`
	Latitude                      Number                                               `json:"latitude"`
	Longitude                     Number                                               `json:"longitude"`
	MapLatitude                   Number                                               `json:"map_latitude"`
	MapLongitude                  Number                                               `json:"map_longitude"`
	MeterReduce                   UnitValue                                            `json:"meter_reduce"`
	MeterReduceTotal              UnitValue                                            `json:"meter_reduce_total"`
	MobileTel                     string                                               `json:"mibile_tel"`
	MonthPr                       string                                               `json:"monthPr"`
	MonthEnergy                   UnitValue                                            `json:"month_energy"`
	MonthEnergyVirgin             UnitValue                                            `json:"month_energy_virgin"`
	MonthEqHours                  Number                                               `json:"month_eq_hours"`
	MonthIncome                   UnitValue                                            `json:"month_income"`
	NoxReduce                     UnitValue                                            `json:"nox_reduce"`
	NoxReduceTotal                UnitValue                                            `json:"nox_reduce_total"`
	OperateYear                   string                                               `json:"operate_year"`
	OperationBusName              string                                               `json:"operation_bus_name"`
	OwnerPsFaultStatus            Number                                               `json:"owner_ps_fault_status"`
	PercentPlanYear               Number                                               `json:"percent_plan_year"`
	PlanEnergyUnit                string                                               `json:"plan_energy_unit"`
	PlanEnergyYear                UnitValue                                            `json:"plan_energy_year"`
	PowderReduce                  UnitValue                                            `json:"powder_reduce"`
	PowderReduceTotal             UnitValue                                            `json:"powder_reduce_total"`
	PowerChargeSet                Bool                                                 `json:"power_charge_setted"`
	Producer                      string                                               `json:"producer"`
	PsCountryId                   Number                                               `json:"ps_country_id"`
	PsFaultStatus                 Number                                               `json:"ps_fault_status"`
	PsHealthStatus                Number                                               `json:"ps_health_status"`
	PsHolder                      string                                               `json:"ps_holder"`
	PsLocation                    string                                               `json:"ps_location"`
	PsName                        string                                               `json:"ps_name"`
	PsShortName                   string                                               `json:"ps_short_name"`
	PsState                       Number                                               `json:"ps_state"`
	PsType                        Number                                               `json:"ps_type"`
	PsTypeName                    string                                               `json:"ps_type_name"`
	PsWindLevel                   string                                               `json:"ps_wind_level"`
	PsWindPos                     string                                               `json:"ps_wind_pos"`
	ReportType                    string                                               `json:"report_type"`
	SelfConsumptionOffsetReminder Number                                               `json:"self_consumption_offset_reminder"`
	ShippingAddress               string                                               `json:"shipping_address"`
	ShippingZipCode               string                                               `json:"shipping_zip_code"`
	So2Reduce                     UnitValue                                            `json:"so2_reduce"`
	So2ReduceTotal                UnitValue                                            `json:"so2_reduce_total"`
	SysScheme                     Number                                               `json:"sys_scheme"`
	TimeZoneId                    Number                                               `json:"time_zone_id"`
	Timezone                      string                                               `json:"timezone"`
	TodayEnergy                   UnitValue                                            `json:"today_energy"`
	TodayEnergyVirgin             UnitValue                                            `json:"today_energy_virgin"`
	TodayIncome                   UnitValue                                            `json:"today_income"`
	TotalEnergy                   UnitValue                                            `json:"total_energy"`
	TotalEnergyVirgin             UnitValue                                            `json:"total_energy_virgin"`
	TotalEnergyYear               UnitValue                                            `json:"total_energy_year"`
	TotalIncome                   UnitValue                                            `json:"total_income"`
	TreeReduce                    UnitValue                                            `json:"tree_reduce"`
	TreeReduceTotal               UnitValue                                            `json:"tree_reduce_total"`
	TuvLevel                      string                                               `json:"tuv_level"`
	ValidFlag                     Bool                                                 `json:"valid_flag"`
	WaitAssignOrderCount          Number                                               `json:"wait_assign_order_count"`
	WaterReduce                   UnitValue                                            `json:"water_reduce"`
	WaterReduceTotal              UnitValue                                            `json:"water_reduce_total"`
	WgsLatitude                   Number                                               `json:"wgs_latitude"`
	WgsLongitude                  Number                                               `json:"wgs_longitude"`
	Year                          Number                                               `json:"year"`
	ZipCode                       string                                               `json:"zip_code"`
	P83012Value                   Number                                               `json:"p83012_value"`
	P83012Unit                    string                                               `json:"p83012_unit"`
	P83013Value                   Number                                               `json:"p83013_value"`
	P83013Unit                    string                                               `json:"p83013_unit"`
	P83036Value                   Number                                               `json:"p83036_value"`
	P83036Unit                    string                                               `json:"p83036_unit"`
	P83016                        Number                                               `json:"p83016"`
	P83016Unit                    string                                               `json:"p83016_unit"`
	P83017                        Number                                               `json:"p83017"`
	P83017Unit                    string                                               `json:"p83017_unit"`
	P83023                        Number                                               `json:"p83023"`
	P83023y                       string                                               `json:"p83023y"`
	P83023year                    string                                               `json:"p83023year"`
	P83023ym                      string                                               `json:"p83023ym"`
	P83043                        Number                                               `json:"p83043"`
	P83044                        Number                                               `json:"p83044"`
	P83045                        Number                                               `json:"p83045"`
	P83072Map                     UnitValue                                            `json:"p83072_map"`
	P83072MapVirgin               UnitValue                                            `json:"p83072_map_virgin"`
	P83073Map                     UnitValue                                            `json:"p83073_map"`
	P83073MapVirgin               UnitValue                                            `json:"p83073_map_virgin"`
	P83074Map                     UnitValue                                            `json:"p83074_map"`
	P83074MapVirgin               UnitValue                                            `json:"p83074_map_virgin"`
	P83075Map                     UnitValue                                            `json:"p83075_map"`
	P83075MapVirgin               UnitValue                                            `json:"p83075_map_virgin"`
	P83076Map                     UnitValue                                            `json:"p83076_map"`
	P83076MapVirgin               UnitValue                                            `json:"p83076_map_virgin"`
	P83077Map                     UnitValue                                            `json:"p83077_map"`
	P83077MapVirgin               UnitValue                                            `json:"p83077_map_virgin"`
	P83078Map                     UnitValue                                            `json:"p83078_map"`
	P83078MapVirgin               UnitValue                                            `json:"p83078_map_virgin"`
	P83079Map                     UnitValue                                            `json:"p83079_map"`
	P83079MapVirgin               UnitValue                                            `json:"p83079_map_virgin"`
	P83080Map                     UnitValue                                            `json:"p83080_map"`
	P83080MapVirgin               UnitValue                                            `json:"p83080_map_virgin"`
	P83088Map                     UnitValue                                            `json:"p83088_map"`
	P83088MapVirgin               UnitValue                                            `json:"p83088_map_virgin"`
	P83089Map                     UnitValue                                            `json:"p83089_map"`
	P83089MapVirgin               UnitValue                                            `json:"p83089_map_virgin"`
	P83094Map                     UnitValue                                            `json:"p83094_map"`
	P83094MapVirgin               UnitValue                                            `json:"p83094_map_virgin"`
	P83095Map                     UnitValue                                            `json:"p83095_map"`
	P83095MapVirgin               UnitValue                                            `json:"p83095_map_virgin"`
	P83097Map                     UnitValue                                            `json:"p83097_map"`
	P83097MapVirgin               UnitValue                                            `json:"p83097_map_virgin"`
	P83100Map                     UnitValue                                            `json:"p83100_map"`
	P83100MapVirgin               UnitValue                                            `json:"p83100_map_virgin"`
	P83101Map                     UnitValue                                            `json:"p83101_map"`
	P83101MapVirgin               UnitValue                                            `json:"p83101_map_virgin"`
	P83102Map                     UnitValue                                            `json:"p83102_map"`
	P83102MapVirgin               UnitValue                                            `json:"p83102_map_virgin"`
	P83102Percent                 Number                                               `json:"p83102_percent"`
	P83105Map                     UnitValue                                            `json:"p83105_map"`
	P83105MapVirgin               UnitValue                                            `json:"p83105_map_virgin"`
	P83106Map                     UnitValue                                            `json:"p83106_map"`
	P83106MapVirgin               UnitValue                                            `json:"p83106_map_virgin"`
	P83107Map                     UnitValue                                            `json:"p83107_map"`
	P83107MapVirgin               UnitValue                                            `json:"p83107_map_virgin"`
	P83118Map                     UnitValue                                            `json:"p83118_map"`
	P83118MapVirgin               UnitValue                                            `json:"p83118_map_virgin"`
	P83119Map                     UnitValue                                            `json:"p83119_map"`
	P83119MapVirgin               UnitValue                                            `json:"p83119_map_virgin"`
	P83120Map                     UnitValue                                            `json:"p83120_map"`
	P83120MapVirgin               UnitValue                                            `json:"p83120_map_virgin"`
	P83121                        Number                                               `json:"p83121"`
	P83122                        Number                                               `json:"p83122"`
	P83123Map                     UnitValue                                            `json:"p83123_map"`
	P83123MapVirgin               UnitValue                                            `json:"p83123_map_virgin"`
	P83124Map                     UnitValue                                            `json:"p83124_map"`
	P83124MapVirgin               UnitValue                                            `json:"p83124_map_virgin"`
	P83125                        Number                                               `json:"p83125"`
	P83126                        Number                                               `json:"p83126"`
	P83128MapVirgin               UnitValue                                            `json:"p83128_map_virgin"`
	P83202Map                     UnitValue                                            `json:"p83202_map"`
	P83202MapVirgin               UnitValue                                            `json:"p83202_map_virgin"`
	ZfzyMap                       UnitValue                                            `json:"zfzy_map"`
	ZfzyMapVirgin                 UnitValue                                            `json:"zfzy_map_virgin"`
	ZjzzMap                       UnitValue                                            `json:"zjzz_map"`
	ZjzzMapVirgin                 UnitValue                                            `json:"zjzz_map_virgin"`
	Images                        CommonPowerStationImages                             `json:"images"`
	RobotNumSweepCapacity         AppServiceGetPsDetailOutputRobotNumSweepCapacity     `json:"robot_num_sweep_capacity"`
	StorageInverterData           []AppServiceGetPsDetailOutputStorageInverterDataItem `json:"storage_inverter_data"`
}

type AppServiceGetPsDetailOutputRobotNumSweepCapacity struct {
	Num           Number `json:"num"`
	SweepCapacity Number `json:"sweep_capacity"`
}

type AppServiceGetPsDetailOutputStorageInverterDataItem struct {
	UpdateTime              string    `json:"update_time"`
	PsKey                   string    `json:"ps_key"`
	CommunicationDevSn      string    `json:"communication_dev_sn"`
	DevFaultStatus          Number    `json:"dev_fault_status"`
	DevStatus               Number    `json:"dev_status"`
	DeviceCode              Number    `json:"device_code"`
	DeviceModelCode         string    `json:"device_model_code"`
	DeviceName              string    `json:"device_name"`
	DeviceState             string    `json:"device_state"`
	DeviceType              Number    `json:"device_type"`
	DrmStatus               Number    `json:"drm_status"`
	DrmStatusName           string    `json:"drm_status_name"`
	HasAmmeter              Bool      `json:"has_ammeter"`
	InstallerDevFaultStatus Number    `json:"installer_dev_fault_status"`
	InverterSn              string    `json:"inverter_sn"`
	OwnerDevFaultStatus     Number    `json:"owner_dev_fault_status"`
	UUID                    Number    `json:"uuid"`
	EnergyFlow              []Number  `json:"energy_flow"`
	P13003Map               UnitValue `json:"p13003_map"`
	P13003MapVirgin         UnitValue `json:"p13003_map_virgin"`
	P13011Map               UnitValue `json:"p13011_map"`
	P13011MapVirgin         UnitValue `json:"p13011_map_virgin"`
	P13115Map               UnitValue `json:"p13115_map"`
	P13115MapVirgin         UnitValue `json:"p13115_map_virgin"`
	P13119Map               UnitValue `json:"p13119_map"`
	P13119MapVirgin         UnitValue `json:"p13119_map_virgin"`
	P13121Map               UnitValue `json:"p13121_map"`
	P13121MapVirgin         UnitValue `json:"p13121_map_virgin"`
	P13126Map               UnitValue `json:"p13126_map"`
	P13126MapVirgin         UnitValue `json:"p13126_map_virgin"`
	P13141                  Number    `json:"p13141"`
	P13142                  Number    `json:"p13142"`
	P13149Map               UnitValue `json:"p13149_map"`
	P13149MapVirgin         UnitValue `json:"p13149_map_virgin"`
	P13150Map               UnitValue `json:"p13150_map"`
	P13150MapVirgin         UnitValue `json:"p13150_map_virgin"`
	P13155                  Number    `json:"p13155"`
}

type AppServiceGetPsDetailWithPsTypeInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetPsDetailWithPsTypeOutput struct {
	BatteryLevelPercent           Number                                                         `json:"battery_level_percent"`
	ChargingDischargingPowerMap   UnitValue                                                      `json:"charging_discharging_power_map"`
	Co2ReduceTotal                UnitValue                                                      `json:"co2_reduce_total"`
	CoalReduceTotal               UnitValue                                                      `json:"coal_reduce_total"`
	ConnectType                   Number                                                         `json:"connect_type"`
	CurrPower                     UnitValue                                                      `json:"curr_power"`
	DesignCapacity                UnitValue                                                      `json:"design_capacity"`
	EnergyScheme                  json.RawMessage                                                `json:"energy_scheme"`
	GcjLatitude                   Number                                                         `json:"gcj_latitude"`
	GcjLongitude                  Number                                                         `json:"gcj_longitude"`
	HasAmmeter                    Bool                                                           `json:"has_ammeter"`
	HouseholdInverterData         json.RawMessage                                                `json:"household_inverter_data"`
	InstallerPsFaultStatus        Number                                                         `json:"installer_ps_fault_status"`
	IsHaveEsInverter              Bool                                                           `json:"is_have_es_inverter"`
	IsSingleInverter              Bool                                                           `json:"is_single_inverter"`
	IsTransformSystem             Bool                                                           `json:"is_transform_system"`
	Latitude                      Number                                                         `json:"latitude"`
	LoadPowerMap                  UnitValue                                                      `json:"load_power_map"`
	LoadPowerMapVirgin            UnitValue                                                      `json:"load_power_map_virgin"`
	Longitude                     Number                                                         `json:"longitude"`
	MapLatitude                   Number                                                         `json:"map_latitude"`
	MapLongitude                  Number                                                         `json:"map_longitude"`
	MeterReduceTotal              UnitValue                                                      `json:"meter_reduce_total"`
	MobileTel                     string                                                         `json:"moble_tel"`
	MonthEnergy                   UnitValue                                                      `json:"month_energy"`
	MonthEnergyVirgin             UnitValue                                                      `json:"month_energy_virgin"`
	MonthIncome                   UnitValue                                                      `json:"month_income"`
	NegativeLoadMsg               json.RawMessage                                                `json:"negative_load_msg"`
	OwnerPsFaultStatus            Number                                                         `json:"owner_ps_fault_status"`
	P83081Map                     UnitValue                                                      `json:"p83081_map"`
	P83081MapVirgin               UnitValue                                                      `json:"p83081_map_virgin"`
	P83102Map                     UnitValue                                                      `json:"p83102_map"`
	P83102MapVirgin               UnitValue                                                      `json:"p83102_map_virgin"`
	P83102Percent                 Number                                                         `json:"p83102_percent"`
	P83118Map                     UnitValue                                                      `json:"p83118_map"`
	P83118MapVirgin               UnitValue                                                      `json:"p83118_map_virgin"`
	P83119Map                     UnitValue                                                      `json:"p83119_map"`
	P83119MapVirgin               UnitValue                                                      `json:"p83119_map_virgin"`
	P83120Map                     UnitValue                                                      `json:"p83120_map"`
	P83120MapVirgin               UnitValue                                                      `json:"p83120_map_virgin"`
	P83122                        Number                                                         `json:"p83122"`
	P83124Map                     UnitValue                                                      `json:"p83124_map"`
	P83124MapVirgin               UnitValue                                                      `json:"p83124_map_virgin"`
	P83202Map                     UnitValue                                                      `json:"p83202_map"`
	P83202MapVirgin               UnitValue                                                      `json:"p83202_map_virgin"`
	P83532MapVirgin               UnitValue                                                      `json:"p83532_map_virgin"`
	ZfzyMap                       UnitValue                                                      `json:"zfzy_map"`
	ZfzyMapVirgin                 UnitValue                                                      `json:"zfzy_map_virgin"`
	ZjzzMap                       UnitValue                                                      `json:"zjzz_map"`
	ZjzzMapVirgin                 UnitValue                                                      `json:"zjzz_map_virgin"`
	PowerChargeSet                Bool                                                           `json:"power_charge_setted"`
	PowerGridPowerMap             UnitValue                                                      `json:"power_grid_power_map"`
	PowerGridPowerMapVirgin       UnitValue                                                      `json:"power_grid_power_map_virgin"`
	PsCountryId                   Number                                                         `json:"ps_country_id"`
	PsDeviceType                  Number                                                         `json:"ps_device_type"`
	PsFaultStatus                 Number                                                         `json:"ps_fault_status"`
	PsHealthStatus                Number                                                         `json:"ps_health_status"`
	PsLocation                    string                                                         `json:"ps_location"`
	PsName                        string                                                         `json:"ps_name"`
	PsKey                         string                                                         `json:"ps_ps_key"`
	PsState                       Bool                                                           `json:"ps_state"`
	PsType                        Number                                                         `json:"ps_type"`
	PvPowerMap                    UnitValue                                                      `json:"pv_power_map"`
	PvPowerMapVirgin              UnitValue                                                      `json:"pv_power_map_virgin"`
	SelfConsumptionOffsetReminder Number                                                         `json:"self_consumption_offset_reminder"`
	So2ReduceTotal                UnitValue                                                      `json:"so2_reduce_total"`
	TodayEnergy                   UnitValue                                                      `json:"today_energy"`
	TodayEnergyVirgin             UnitValue                                                      `json:"today_energy_virgin"`
	TodayIncome                   UnitValue                                                      `json:"today_income"`
	TotalEnergy                   UnitValue                                                      `json:"total_energy"`
	TotalEnergyVirgin             UnitValue                                                      `json:"total_energy_virgin"`
	TotalIncome                   UnitValue                                                      `json:"total_income"`
	TreeReduceTotal               UnitValue                                                      `json:"tree_reduce_total"`
	ValidFlag                     Bool                                                           `json:"valid_flag"`
	WgsLatitude                   Number                                                         `json:"wgs_latitude"`
	WgsLongitude                  Number                                                         `json:"wgs_longitude"`
	StorageInverterData           []AppServiceGetPsDetailWithPsTypeOutputStorageInverterDataItem `json:"storage_inverter_data"`
	RobotNumSweepCapacity         AppServiceGetPsDetailWithPsTypeOutputRobotNumSweepCapacity     `json:"robot_num_sweep_capacity"`
}

type AppServiceGetPsDetailWithPsTypeOutputRobotNumSweepCapacity struct {
	Num           Number `json:"num"`
	SweepCapacity Number `json:"sweep_capacity"`
}

type AppServiceGetPsDetailWithPsTypeOutputStorageInverterDataItem struct {
	PsKey                   string    `json:"ps_key"`
	UUID                    Number    `json:"uuid"`
	CommunicationDevSn      string    `json:"communication_dev_sn"`
	DevStatus               Number    `json:"dev_status"`
	DeviceCode              Number    `json:"device_code"`
	DeviceModelCode         string    `json:"device_model_code"`
	DeviceName              string    `json:"device_name"`
	DeviceState             Number    `json:"device_state"`
	DeviceType              Number    `json:"device_type"`
	DrmStatus               Number    `json:"drm_status"`
	DrmStatusName           string    `json:"drm_status_name"`
	EnergyFlow              []Number  `json:"energy_flow"`
	HasAmmeter              Bool      `json:"has_ammeter"`
	InstallerDevFaultStatus Number    `json:"installer_dev_fault_status"`
	InverterSn              string    `json:"inverter_sn"`
	OwnerDevFaultStatus     Number    `json:"owner_dev_fault_status"`
	P13003Map               UnitValue `json:"p13003_map"`
	P13003MapVirgin         UnitValue `json:"p13003_map_virgin"`
	P13119Map               UnitValue `json:"p13119_map"`
	P13119MapVirgin         UnitValue `json:"p13119_map_virgin"`
	P13121Map               UnitValue `json:"p13121_map"`
	P13121MapVirgin         UnitValue `json:"p13121_map_virgin"`
	P13126Map               UnitValue `json:"p13126_map"`
	P13126MapVirgin         UnitValue `json:"p13126_map_virgin"`
	P13141                  Number    `json:"p13141"`
	P13149Map               UnitValue `json:"p13149_map"`
	P13149MapVirgin         UnitValue `json:"p13149_map_virgin"`
	P13150Map               UnitValue `json:"p13150_map"`
	P13150MapVirgin         UnitValue `json:"p13150_map_virgin"`
}

type AppServiceGetPsHealthStateInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetPsHealthStateOutput struct {
	PsFaultStatus  string `json:"ps_fault_status"`
	PsHealthStatus string `json:"ps_health_status"`
	PsState        Bool   `json:"ps_state"`
}

type AppServiceGetPsInstallerByPsIdInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetPsInstallerByPsIdOutput struct {
	PsId           Number          `json:"ps_id"`
	PsType         Number          `json:"ps_type"`
	RootOrgId      Number          `json:"root_org_id"`
	InstallerOrgId Number          `json:"installer_org_id"`
	Installer      string          `json:"installer"`
	InstallerEmail string          `json:"installer_email"`
	InstallerPhone string          `json:"installer_phone"`
	OrgIndexCode   string          `json:"org_index_code"`
	OrgURL         json.RawMessage `json:"org_url"`
}

type AppServiceGetPsInstallerOrgInfoByPsIdInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetPsInstallerOrgInfoByPsIdOutput struct {
	PsOrgInfoList []AppServiceGetPsInstallerOrgInfoByPsIdOutputPsOrgInfoListItem `json:"ps_org_info_list"`
}

type AppServiceGetPsInstallerOrgInfoByPsIdOutputPsOrgInfoListItem struct {
	OrgId           Number `json:"org_id"`
	OrgName         string `json:"org_name"`
	OrgIndexCode    string `json:"org_index_code"`
	DealerOrgCode   string `json:"dealer_org_code"`
	PsDealerOrgCode string `json:"ps_dealer_org_code"`
	Installer       string `json:"installer"`
	InstallerEmail  string `json:"installer_email"`
	InstallerPhone  string `json:"installer_phone"`
	UpOrgID         Number `json:"up_org_id"`
}

type AppServiceGetPsListByNameOutput = []AppServiceGetPsListByNameOutputItem

type AppServiceGetPsListByNameOutputItem struct {
	PsId         Number `json:"ps_id"`
	PsName       string `json:"ps_name"`
	PsShortName  string `json:"ps_short_name"`
	PsTimezone   string `json:"ps_timezone"`
	PsTimezoneId Number `json:"ps_timezone_id"`
	ShareType    Number `json:"share_type"`
}

type AppServiceGetPsListForPsDataByPsIdInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetPsListForPsDataByPsIdOutput = CommonDevice

type AppServiceGetPsListOutput struct {
	PageList []CommonDevice `json:"pageList"`
	RowCount Number         `json:"rowCount"`
}

type AppServiceGetPsListStaticDataOutput struct {
	PageList []AppServiceGetPsListStaticDataOutputPageListItem `json:"pageList"`
	RowCount Number                                            `json:"rowCount"`
}

type AppServiceGetPsListStaticDataOutputPageListItem struct {
	PsId                   Number          `json:"ps_id"`
	PsName                 string          `json:"ps_name"`
	PsShortName            string          `json:"ps_short_name"`
	PsStatus               Bool            `json:"ps_status"`
	PsType                 Number          `json:"ps_type"`
	AreaId                 json.RawMessage `json:"area_id"`
	DesignCapacity         Number          `json:"design_capacity"`
	GprsLatitude           Number          `json:"gprs_latitude"`
	GprsLongitude          Number          `json:"gprs_longitude"`
	InstallDate            string          `json:"install_date"`
	InstallerPsFaultStatus Number          `json:"installer_ps_fault_status"`
	Latitude               Number          `json:"latitude"`
	Location               string          `json:"location"`
	Longitude              Number          `json:"longitude"`
	MapLatitude            Number          `json:"map_latitude"`
	MapLongitude           Number          `json:"map_longitude"`
	OwnerPsFaultStatus     Number          `json:"owner_ps_fault_status"`
	PsFaultStatus          Number          `json:"ps_fault_status"`
	ValidFlag              Bool            `json:"valid_flag"`
	WaitAssignOrderCount   Number          `json:"wait_assign_order_count"`
}

type AppServiceGetPsReportInput struct {
	ReportType Number `json:"report_type"`
	DateId     string `json:"date_id"`
}

type AppServiceGetPsReportOutput struct {
	PsDateRangeTotalData AppServiceGetPsReportTotalData            `json:"ps_range_totals"`
	PsTotalData          AppServiceGetPsReportTotalData            `json:"ps_totals"`
	ReportListData       AppServiceGetPsReportOutputReportListData `json:"report_list_data"`
}

type AppServiceGetPsReportOutputReportListData struct {
	Co2ReduceUnit          string                                                  `json:"co2_reduce_unit"`
	PowerQuantityTotalUnit string                                                  `json:"power_quantity_total_unit"`
	PsInstalledPowerUnit   string                                                  `json:"ps_installed_power_unit"`
	PsTotalCo2ReduceUnit   string                                                  `json:"ps_total_co2_reduce_unit"`
	PsTotalPowerUnit       string                                                  `json:"ps_total_power_unit"`
	RowCount               Number                                                  `json:"rowCount"`
	PageList               []AppServiceGetPsReportOutputReportListDataPageListItem `json:"pageList"`
}

type AppServiceGetPsReportOutputReportListDataPageListItem struct {
	PsId               Number                        `json:"ps_id"`
	PsName             string                        `json:"ps_name"`
	PsType             Number                        `json:"ps_type"`
	ShareType          string                        `json:"share_type"`
	Co2Reduce          Number                        `json:"co2_reduce"`
	PowerQuantityTotal Number                        `json:"power_quantity_total"`
	PsInstalledPower   Number                        `json:"ps_installed_power"`
	PsTotalCo2Reduce   Number                        `json:"ps_total_co2_reduce"`
	PsTotalPower       Number                        `json:"ps_total_power"`
	TotalProfit        Number                        `json:"total_profit"`
	IncomeUnitName     string                        `json:"income_unit_name"`
	ProfitList         []AppServiceGetPsReportProfit `json:"profit_list"`
}

type AppServiceGetPsReportProfit struct {
	IncomeUnitId   Number `json:"income_unit_id"`
	IncomeUnitName string `json:"income_unit_name"`
	TotalProfit    Number `json:"total_profit"`
}

type AppServiceGetPsReportTotalData struct {
	MinDateId                      string                        `json:"min_date_id"`
	Co2Reduce                      Number                        `json:"co2_reduce"`
	Co2ReduceMap                   UnitValue                     `json:"co2_reduce_map"`
	Co2ReduceOriginalUnit          string                        `json:"co2_reduce_original_unit"`
	PowerQuantityTotal             Number                        `json:"power_quantity_total"`
	PowerQuantityTotalMap          UnitValue                     `json:"power_quantity_total_map"`
	PowerQuantityTotalOriginalUnit string                        `json:"power_quantity_total_original_unit"`
	TotalProfit                    Number                        `json:"total_profit"`
	ProfitList                     []AppServiceGetPsReportProfit `json:"profit_list"`
}

type AppServiceGetPsUserOutput struct {
	BackgroundColor              Number                               `json:"background_color"`
	BloodType                    string                               `json:"blood_type"`
	CountryId                    Number                               `json:"country_id"`
	CountryName                  string                               `json:"country_name"`
	CreateDate                   string                               `json:"create_date"`
	CreateUserId                 Number                               `json:"create_user_id"`
	DiseaseHis                   string                               `json:"disease_his"`
	Email                        string                               `json:"email"`
	EnglishName                  string                               `json:"english_name"`
	IsAgreeGdpr                  Bool                                 `json:"is_agree_gdpr"`
	IsCanModifyUserAccount       Bool                                 `json:"is_can_modify_user_account"`
	IsDst                        Bool                                 `json:"is_dst"`
	IsGdpr                       Bool                                 `json:"is_gdpr"`
	IsNewVersion                 Bool                                 `json:"is_new_version"`
	IsOpenProtocol               Bool                                 `json:"is_open_protocol"`
	IsReceiveNotice              Bool                                 `json:"is_receive_notice"`
	IsSharePosition              Bool                                 `json:"is_share_position"`
	IsValidMobileEmail           Bool                                 `json:"is_valid_mobile_email"`
	LackOfInformation            Number                               `json:"lack_of_information"`
	Language                     string                               `json:"language"`
	MobileTel                    string                               `json:"moble_tel"`
	OrgId                        Number                               `json:"org_id"`
	PhotoId                      Number                               `json:"photo_id"`
	PhotoURL                     string                               `json:"photo_url"`
	RootOrgId                    Number                               `json:"root_org_id"`
	Sex                          string                               `json:"sex"`
	Stylename                    string                               `json:"stylename"`
	TimeZoneId                   Number                               `json:"time_zone_id"`
	Timezone                     string                               `json:"timezone"`
	UserAccount                  string                               `json:"user_account"`
	UserAccountModifyCount       Number                               `json:"user_account_modify_count"`
	UserAccountModifyRemainTimes Number                               `json:"user_account_modify_remain_times"`
	UserDealerOrgCode            string                               `json:"user_dealer_org_code"`
	UserId                       Number                               `json:"user_id"`
	UserLanguage                 string                               `json:"user_language"`
	UserLevel                    Number                               `json:"user_level"`
	UserName                     string                               `json:"user_name"`
	UserOrgInfo                  AppServiceGetPsUserOutputUserOrgInfo `json:"user_org_info"`
	UserPassword                 string                               `json:"user_password"`
	UserTelNationCode            string                               `json:"user_tel_nation_code"`
	ValidFlag                    Number                               `json:"valid_flag"`
	Voice                        Number                               `json:"voice"`
	WorkTel                      string                               `json:"work_tel"`
}

type AppServiceGetPsUserOutputUserOrgInfo struct {
	DealerOrgCode                 string `json:"dealer_org_code"`
	Email                         string `json:"email"`
	Installer                     string `json:"installer"`
	InstallerEmail                string `json:"installer_email"`
	InstallerPhone                string `json:"installer_phone"`
	IsCountryDefaultDealerOrgCode Bool   `json:"is_country_default_dealer_org_code"`
	MobileTel                     string `json:"moble_tel"`
	OrgId                         Number `json:"org_id"`
	OrgIndexCode                  string `json:"org_index_code"`
	OrgName                       string `json:"org_name"`
	UpDealerEmail                 string `json:"up_dealer_email"`
	UpDealerMobileTel             string `json:"up_dealer_moble_tel"`
	UpDealerOrgCode               string `json:"up_dealer_org_code"`
	UpDealerOrgInstaller          string `json:"up_dealer_org_installer"`
	UpDealerOrgInstallerEmail     string `json:"up_dealer_org_installer_email"`
	UpDealerOrgInstallerPhone     string `json:"up_dealer_org_installer_phone"`
	UpDealerUserName              string `json:"up_dealer_user_name"`
	UpDealerUserTelNationCode     string `json:"up_dealer_user_tel_nation_code"`
	UpOrgId                       Number `json:"up_org_id"`
	UpOrgName                     string `json:"up_org_name"`
	UserName                      string `json:"user_name"`
	UserTelNationCode             string `json:"user_tel_nation_code"`
}

type AppServiceGetPsWeatherListInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetPsWeatherListOutput struct {
	WeatherList []AppServiceGetPsWeatherListOutputWeatherListItem `json:"weather_list"`
}

type AppServiceGetPsWeatherListOutputWeatherListItem struct {
	DateTime   string `json:"date_time"`
	PsId       Number `json:"ps_id"`
	Chill      Number `json:"chill"`
	Code       Number `json:"code"`
	CodeName   string `json:"code_name"`
	Direction  Number `json:"direction"`
	HighF      Number `json:"high"`
	HighC      Number `json:"highc"`
	Humidity   Number `json:"humidity"`
	LowF       Number `json:"low"`
	LowC       Number `json:"lowc"`
	Pressure   Number `json:"pressure"`
	Rising     Number `json:"rising"`
	Speed      Number `json:"speed"`
	Sunrise    string `json:"sunrise"`
	Sunset     string `json:"sunset"`
	Visibility Number `json:"visibility"`
}

type AppServiceGetRegionalTreeOutput struct {
	ResultList []AppServiceGetRegionalTreeOutputResultListItem `json:"resultList"`
}

type AppServiceGetRegionalTreeOutputResultListItem struct {
	PsId       Number `json:"ps_id"`
	Id         string `json:"id"`
	Name       string `json:"name"`
	OrgId      Number `json:"org_id"`
	ParentId   Number `json:"pId"`
	Checked    Bool   `json:"checked"`
	IsParent   Bool   `json:"isParent"`
	IsFirstOrg Bool   `json:"isFirstOrg"`
	Open       Bool   `json:"open"`
	ShareType  Number `json:"share_type"`
}

type AppServiceGetRemoteParamSettingListInput struct {
	CurPage    Number `json:"curPage"`
	Size       Number `json:"size"`
	DeviceType Number `json:"device_type"`
}

type AppServiceGetRemoteParamSettingListOutput struct {
	PageList []AppServiceGetRemoteParamSettingListOutputPageListItem `json:"pageList"`
	RowCount Number                                                  `json:"rowCount"`
}

type AppServiceGetRemoteParamSettingListOutputPageListItem struct {
	PsId                   Number          `json:"ps_id"`
	PsName                 string          `json:"ps_name"`
	PsShortName            string          `json:"ps_short_name"`
	AapProtocolNum         string          `json:"aap_protocol_num"`
	AppProtocolNum         string          `json:"app_protocol_num"`
	CommandStatus          Number          `json:"command_status"`
	CommunicationDevSn     string          `json:"communication_dev_sn"`
	CommunicationDevUUID   Number          `json:"communication_dev_uuid"`
	CountryId              Number          `json:"country_id"`
	CountryName            string          `json:"country_name"`
	DataFlagDetail         Number          `json:"data_flag_detail"`
	DeviceArea             string          `json:"device_area"`
	DeviceCode             Number          `json:"device_code"`
	DeviceModel            string          `json:"device_model"`
	DeviceModelId          Number          `json:"device_model_id"`
	DeviceName             string          `json:"device_name"`
	DeviceProSn            string          `json:"device_pro_sn"`
	DeviceType             Number          `json:"device_type"`
	GridCompanyName        string          `json:"grid_company_name"`
	GridId                 json.RawMessage `json:"grid_id"`
	GridTypeId             Number          `json:"grid_type_id"`
	GridTypeName           string          `json:"grid_type_name"`
	GridTypeOriginName     string          `json:"grid_type_origin_name"`
	IacProtocolNum         string          `json:"iac_protocol_num"`
	InverterModelType      Number          `json:"inverter_model_type"`
	ParamSetCountryId      Number          `json:"param_set_country_id"`
	LoggerCode             Number          `json:"logger_code"`
	ShareType              string          `json:"share_type"`
	Sn                     string          `json:"sn"`
	RatedPower             string          `json:"rated_power"`
	UUID                   Number          `json:"uuid"`
	IsCountryCheck         Bool            `json:"is_country_check"`
	IsHaveVersion          Bool            `json:"is_haveversion"`
	IsInit                 Bool            `json:"is_init"`
	IsNeedModbusAddress    Bool            `json:"is_need_modbus_address"`
	IsReadSet              Bool            `json:"is_read_set"`
	IsReset                Bool            `json:"is_reset"`
	IsSupportParamSet      Bool            `json:"is_support_param_set"`
	IsSupportRemoteUpgrade Bool            `json:"is_support_remote_upgrade"`
	IsThirdParty           Bool            `json:"is_third_party"`
	IsUploadedSelfDesc     Bool            `json:"is_uploaded_self_desc"`
	IsUseIacAppProtocol    Bool            `json:"is_use_iac_app_protocol"`
	AapProtocolVersion     string          `json:"aap_protocol_version"`
	AppProtocolVersion     string          `json:"app_protocol_version"`
	ArmVersion             string          `json:"arm_version"`
	BatVersion             string          `json:"bat_version"`
	CpldVersion            string          `json:"cpld_version"`
	IacProtocolVersion     string          `json:"iac_protocol_version"`
	LcdVersion             string          `json:"lcd_version"`
	MVersion               string          `json:"m_version"`
	MachineVersion         string          `json:"machine_version"`
	MasterNodeVersion      string          `json:"master_node_version"`
	McuVersion             string          `json:"mcu_version"`
	MdspVersion            string          `json:"mdsp_version"`
	PvdVersion             string          `json:"pvd_version"`
	SdspVersion            string          `json:"sdsp_version"`
	TempVersion            string          `json:"temp_version"`
	UpgradeVersion         string          `json:"upgrade_version"`
	Version                string          `json:"version"`
	Version1               string          `json:"version1"`
	Version2               string          `json:"version2"`
	Version3               string          `json:"version3"`
	Version4               string          `json:"version4"`
	Version5               string          `json:"version5"`
	Version6               string          `json:"version6"`
	Version7               string          `json:"version7"`
	Version8               string          `json:"version8"`
	Version9               string          `json:"version9"`
	Version10              string          `json:"version10"`
	Version11              string          `json:"version11"`
	Version12              string          `json:"version12"`
}

type AppServiceGetRemoteUpgradeDeviceListInput struct {
	DeviceType Number `json:"device_type"`
}

type AppServiceGetRemoteUpgradeDeviceListOutput struct {
	MModuleNameList []string                                                 `json:"m_module_name_list"`
	PageList        []AppServiceGetRemoteUpgradeDeviceListOutputPageListItem `json:"pageList"`
	RowCount        Number                                                   `json:"rowCount"`
}

type AppServiceGetRemoteUpgradeDeviceListOutputPageListItem struct {
	PsKey                string                                                                    `json:"ps_key"`
	PsId                 Number                                                                    `json:"ps_id"`
	DeviceType           Number                                                                    `json:"device_type"`
	DeviceCode           Number                                                                    `json:"device_code"`
	ChannelId            Number                                                                    `json:"chnnl_id"`
	Sn                   string                                                                    `json:"sn"`
	PsName               string                                                                    `json:"ps_name"`
	PsShortName          string                                                                    `json:"ps_short_name"`
	CommunicationDevUUId Number                                                                    `json:"communication_dev_uuid"`
	CommunicationModel   Number                                                                    `json:"communication_model"`
	CountryId            Number                                                                    `json:"country_id"`
	DataFlagDetail       Number                                                                    `json:"data_flag_detail"`
	DevStatus            Number                                                                    `json:"dev_status"`
	DeviceArea           string                                                                    `json:"device_area"`
	DeviceModel          string                                                                    `json:"device_model"`
	DeviceModelId        Number                                                                    `json:"device_model_id"`
	DeviceName           string                                                                    `json:"device_name"`
	DeviceSn             string                                                                    `json:"device_sn"`
	DeviceTypeName       string                                                                    `json:"device_type_name"`
	GridTypeId           Number                                                                    `json:"grid_type_id"`
	LoggerCode           Number                                                                    `json:"logger_code"`
	UUID                 Number                                                                    `json:"uuid"`
	IsEnable             Bool                                                                      `json:"is_enable"`
	IsHaveVersion        Bool                                                                      `json:"is_haveversion"`
	ArmVersion           string                                                                    `json:"arm_version"`
	BatVersion           string                                                                    `json:"bat_version"`
	BatteryVersion       string                                                                    `json:"battery_version"`
	CpldVersion          string                                                                    `json:"cpld_version"`
	FirmwareVersionInfo  AppServiceGetRemoteUpgradeDeviceListOutputPageListItemFirmwareVersionInfo `json:"firmware_version_info"`
	LcdVersion           string                                                                    `json:"lcd_version"`
	MVersion             string                                                                    `json:"m_version"`
	McuVersion           string                                                                    `json:"mcu_version"`
	MdspVersion          string                                                                    `json:"mdsp_version"`
	PvdVersion           string                                                                    `json:"pvd_version"`
	SdspVersion          string                                                                    `json:"sdsp_version"`
	SystemVersion        string                                                                    `json:"system_version"`
	TempVersion          string                                                                    `json:"temp_version"`
	UpgradeVersion       string                                                                    `json:"upgrade_version"`
	Version1             string                                                                    `json:"version1"`
	Version2             string                                                                    `json:"version2"`
	Version3             string                                                                    `json:"version3"`
	Version4             string                                                                    `json:"version4"`
	Version5             string                                                                    `json:"version5"`
	Version6             string                                                                    `json:"version6"`
	Version7             string                                                                    `json:"version7"`
	Version8             string                                                                    `json:"version8"`
	Version9             string                                                                    `json:"version9"`
	Version10            string                                                                    `json:"version10"`
	Version11            string                                                                    `json:"version11"`
	Version12            string                                                                    `json:"version12"`
}

type AppServiceGetRemoteUpgradeDeviceListOutputPageListItemFirmwareVersionInfo struct {
	BatVersion  string `json:"bat_version"`
	LcdVersion  string `json:"lcd_version"`
	MdspVersion string `json:"mdsp_version"`
	SdspVersion string `json:"sdsp_version"`
}

type AppServiceGetRemoteUpgradeSubTasksListInput struct {
	QueryType string `json:"query_type"`
	TaskId    string `json:"task_id"`
}

type AppServiceGetRemoteUpgradeSubTasksListOutput struct {
	PageList []json.RawMessage `json:"pageList"`
	RowCount Number            `json:"rowCount"`
}

type AppServiceGetRemoteUpgradeTaskListInput struct {
	PsIdList []Number `json:"ps_id_list"`
}

type AppServiceGetReportDataDataList struct {
	DateId                               string          `json:"date_id"`
	PsId                                 Number          `json:"ps_id"`
	TimeStamp                            json.RawMessage `json:"time_stamp"`
	UpdateTime                           string          `json:"update_time"`
	DeviceName                           json.RawMessage `json:"device_name"`
	UUID                                 json.RawMessage `json:"uuid"`
	Co2Reduce                            Number          `json:"co2_reduce"`
	CitySubsidyCharge                    Number          `json:"city_subsidy_charge"`
	CitySubsidyChargeOriginalUnit        string          `json:"city_subsidy_charge_original_unit"`
	CitySubsidyChargeTran                Number          `json:"city_subsidy_charge_tran"`
	CitySubsidyChargeUnit                string          `json:"city_subsidy_charge_unit"`
	CountrySubsidyCharge                 Number          `json:"country_subsidy_charge"`
	CountrySubsidyChargeOriginalUnit     string          `json:"country_subsidy_charge_original_unit"`
	CountrySubsidyChargeTran             Number          `json:"country_subsidy_charge_tran"`
	CountrySubsidyChargeUnit             string          `json:"country_subsidy_charge_unit"`
	CountySubsidyCharge                  Number          `json:"county_subsidy_charge"`
	CountySubsidyChargeOriginalUnit      string          `json:"county_subsidy_charge_original_unit"`
	CountySubsidyChargeTran              Number          `json:"county_subsidy_charge_tran"`
	CountySubsidyChargeUnit              string          `json:"county_subsidy_charge_unit"`
	CuspCharge                           Number          `json:"cusp_charge"`
	CuspChargeOriginalUnit               string          `json:"cusp_charge_original_unit"`
	CuspChargeTran                       Number          `json:"cusp_charge_tran"`
	CuspChargeUnit                       string          `json:"cusp_charge_unit"`
	FlatCharge                           Number          `json:"flat_charge"`
	FlatChargeOriginalUnit               string          `json:"flat_charge_original_unit"`
	FlatChargeTran                       Number          `json:"flat_charge_tran"`
	FlatChargeUnit                       string          `json:"flat_charge_unit"`
	PeakCharge                           Number          `json:"peak_charge"`
	PeakChargeOriginalUnit               string          `json:"peak_charge_original_unit"`
	PeakChargeTran                       Number          `json:"peak_charge_tran"`
	PeakChargeUnit                       string          `json:"peak_charge_unit"`
	ProvinceSubsidyCharge                Number          `json:"province_subsidy_charge"`
	ProvinceSubsidyChargeOriginalUnit    string          `json:"province_subsidy_charge_original_unit"`
	ProvinceSubsidyChargeTran            Number          `json:"province_subsidy_charge_tran"`
	ProvinceSubsidyChargeUnit            string          `json:"province_subsidy_charge_unit"`
	ValleyCharge                         Number          `json:"valley_charge"`
	ValleyChargeOriginalUnit             string          `json:"valley_charge_original_unit"`
	ValleyChargeTran                     Number          `json:"valley_charge_tran"`
	ValleyChargeUnit                     string          `json:"valley_charge_unit"`
	NetPowerProfit                       Number          `json:"net_power_profit"`
	NetPowerProfitOriginalUnit           string          `json:"net_power_profit_original_unit"`
	NetPowerProfitTran                   Number          `json:"net_power_profit_tran"`
	NetPowerProfitUnit                   string          `json:"net_power_profit_unit"`
	SubsidyProfit                        Number          `json:"subsidy_profit"`
	SubsidyProfitOriginalUnit            string          `json:"subsidy_profit_original_unit"`
	SubsidyProfitTran                    Number          `json:"subsidy_profit_tran"`
	SubsidyProfitUnit                    string          `json:"subsidy_profit_unit"`
	TotalProfit                          Number          `json:"total_profit"`
	TotalProfitOriginalUnit              string          `json:"total_profit_original_unit"`
	TotalProfitTran                      Number          `json:"total_profit_tran"`
	TotalProfitUnit                      string          `json:"total_profit_unit"`
	UsePowerByDiscountProfit             Number          `json:"use_power_by_discount_profit"`
	UsePowerByDiscountProfitOriginalUnit string          `json:"use_power_by_discount_profit_original_unit"`
	UsePowerByDiscountProfitTran         Number          `json:"use_power_by_discount_profit_tran"`
	UsePowerByDiscountProfitUnit         string          `json:"use_power_by_discount_profit_unit"`
	UsePowerProfit                       Number          `json:"use_power_profit"`
	UsePowerProfitOriginalUnit           string          `json:"use_power_profit_original_unit"`
	UsePowerProfitTran                   Number          `json:"use_power_profit_tran"`
	UsePowerProfitUnit                   string          `json:"use_power_profit_unit"`
	CuspNetPowerQuantity                 Number          `json:"cusp_net_power_quantity"`
	CuspNetPowerQuantityTran             Number          `json:"cusp_net_power_quantity_tran"`
	CuspNetPowerQuantityUnit             string          `json:"cusp_net_power_quantity_unit"`
	CuspPowerQuantity                    Number          `json:"cusp_power_quantity"`
	CuspPowerQuantityTran                Number          `json:"cusp_power_quantity_tran"`
	CuspPowerQuantityUnit                string          `json:"cusp_power_quantity_unit"`
	CuspUsePowerQuantity                 Number          `json:"cusp_use_power_quantity"`
	CuspUsePowerQuantityTran             Number          `json:"cusp_use_power_quantity_tran"`
	CuspUsePowerQuantityUnit             string          `json:"cusp_use_power_quantity_unit"`
	FlatNetPowerQuantity                 Number          `json:"flat_net_power_quantity"`
	FlatNetPowerQuantityTran             Number          `json:"flat_net_power_quantity_tran"`
	FlatNetPowerQuantityUnit             string          `json:"flat_net_power_quantity_unit"`
	FlatPowerQuantity                    Number          `json:"flat_power_quantity"`
	FlatPowerQuantityTran                Number          `json:"flat_power_quantity_tran"`
	FlatPowerQuantityUnit                string          `json:"flat_power_quantity_unit"`
	FlatUsePowerQuantity                 Number          `json:"flat_use_power_quantity"`
	FlatUsePowerQuantityTran             Number          `json:"flat_use_power_quantity_tran"`
	FlatUsePowerQuantityUnit             string          `json:"flat_use_power_quantity_unit"`
	NetPowerQuantityTotal                Number          `json:"net_power_quantity_total"`
	NetPowerQuantityTotalTran            Number          `json:"net_power_quantity_total_tran"`
	NetPowerQuantityTotalUnit            string          `json:"net_power_quantity_total_unit"`
	PeakNetPowerQuantity                 Number          `json:"peak_net_power_quantity"`
	PeakNetPowerQuantityTran             Number          `json:"peak_net_power_quantity_tran"`
	PeakNetPowerQuantityUnit             string          `json:"peak_net_power_quantity_unit"`
	PeakPowerQuantity                    Number          `json:"peak_power_quantity"`
	PeakPowerQuantityTran                Number          `json:"peak_power_quantity_tran"`
	PeakPowerQuantityUnit                string          `json:"peak_power_quantity_unit"`
	PeakUsePowerQuantity                 Number          `json:"peak_use_power_quantity"`
	PeakUsePowerQuantityTran             Number          `json:"peak_use_power_quantity_tran"`
	PeakUsePowerQuantityUnit             string          `json:"peak_use_power_quantity_unit"`
	PowerQuantityTotal                   Number          `json:"power_quantity_total"`
	PowerQuantityTotalTran               Number          `json:"power_quantity_total_tran"`
	PowerQuantityTotalUnit               string          `json:"power_quantity_total_unit"`
	UsePowerQuantityTotal                Number          `json:"use_power_quantity_total"`
	UsePowerQuantityTotalTran            Number          `json:"use_power_quantity_total_tran"`
	UsePowerQuantityTotalUnit            string          `json:"use_power_quantity_total_unit"`
	ValleyNetPowerQuantity               Number          `json:"valley_net_power_quantity"`
	ValleyNetPowerQuantityTran           Number          `json:"valley_net_power_quantity_tran"`
	ValleyNetPowerQuantityUnit           string          `json:"valley_net_power_quantity_unit"`
	ValleyPowerQuantity                  Number          `json:"valley_power_quantity"`
	ValleyPowerQuantityTran              Number          `json:"valley_power_quantity_tran"`
	ValleyPowerQuantityUnit              string          `json:"valley_power_quantity_unit"`
	ValleyUsePowerQuantity               Number          `json:"valley_use_power_quantity"`
	ValleyUsePowerQuantityTran           Number          `json:"valley_use_power_quantity_tran"`
	ValleyUsePowerQuantityUnit           string          `json:"valley_use_power_quantity_unit"`
}

type AppServiceGetReportDataInput struct {
	PsId       Number `json:"ps_id"`
	ReportType Number `json:"report_type"`
}

type AppServiceGetReportDataOutput struct {
	MinDateId json.RawMessage                   `json:"min_date_id"`
	Info      CommonReportInfo                  `json:"info"`
	DataList  []AppServiceGetReportDataDataList `json:"dataList"`
	Total     []AppServiceGetReportDataDataList `json:"total"`
}

type AppServiceGetReportEmailConfigInfoOutput struct {
	ReportEmailConfigInfoList []AppServiceGetReportEmailConfigInfoOutputReportEmailConfigInfoListItem `json:"report_email_config_info_list"`
}

type AppServiceGetReportEmailConfigInfoOutputReportEmailConfigInfoListItem struct {
	Email      string                                                                                `json:"email"`
	ReportList []AppServiceGetReportEmailConfigInfoOutputReportEmailConfigInfoListItemReportListItem `json:"report_list"`
}

type AppServiceGetReportEmailConfigInfoOutputReportEmailConfigInfoListItemReportListItem struct {
	CreateTime                 string `json:"create_time"`
	CreateUserId               Number `json:"create_user_id"`
	EmailAddTime               string `json:"email_add_time"`
	Id                         Number `json:"id"`
	IsAllowEmailSend           Bool   `json:"is_allow_email_send"`
	IsBank                     Bool   `json:"is_bank"`
	IsCanRenewSendConfirmEmail Bool   `json:"is_can_renew_send_confirm_email"`
	IsNewWeb                   Bool   `json:"is_new_web"`
	OrderId                    Number `json:"order_id"`
	ReSendConfirmEmailTime     string `json:"re_send_confirm_email_time"`
	ReportId                   Number `json:"report_id"`
	ReportName                 string `json:"report_name"`
	SendEmail                  string `json:"send_email"`
	Status                     Bool   `json:"status"`
	TimeDimension              Number `json:"time_dimension"`
	Type                       Number `json:"type"`
	UpdateTime                 string `json:"update_time"`
	UserId                     Number `json:"user_id"`
}

type AppServiceGetRobotDynamicCleaningViewInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceGetRobotDynamicCleaningViewOutput struct {
	DynamicRobot []json.RawMessage `json:"dynamic_robot"`
	LoggerSn     []json.RawMessage `json:"logger_sn"`
	Status       json.RawMessage   `json:"status"`
}

type AppServiceGetSendReportConfigCronOutput struct {
	Schedule AppServiceGetSendReportConfigCronSchedule `json:"schedule"`
}

type AppServiceGetSendReportConfigCronSchedule = map[string]string

type AppServiceGetSnConnectionInfoInput struct {
	Size    Number `json:"size"`
	CurPage Number `json:"curPage"`
}

type AppServiceGetSnConnectionInfoOutput struct {
	CurPage    Number            `json:"curPage"`
	IsMore     Number            `json:"isMore"`
	PageList   []json.RawMessage `json:"pageList"`
	RowCount   Number            `json:"rowCount"`
	Size       Number            `json:"size"`
	StartIndex Number            `json:"startIndex"`
	TotalPage  Number            `json:"totalPage"`
}

type AppServiceGetSungwsGlobalConfigCacheConfig struct {
	Id                  Number `json:"id"`
	CreateTime          string `json:"create_time"`
	UpdateTime          string `json:"update_time"`
	CheckState          string `json:"check_state"`
	CreateUser          Number `json:"create_user"`
	DevKey              string `json:"dev_key"`
	DevKeyNew           string `json:"dev_key_new"`
	EnAbbr              string `json:"en_abbr"`
	EntryCategory       Number `json:"entry_category"`
	EntryPermission     Number `json:"entry_permission"`
	IndustryStandard    string `json:"industry_standard"`
	ItemType            Number `json:"item_type"`
	LogicDel            Number `json:"logic_del"`
	Module              string `json:"module"`
	NeutralTransId      Number `json:"neutral_trans_id"`
	OldId               Number `json:"old_id"`
	Path                string `json:"path"`
	Polysemy            Number `json:"polysemy"`
	TermMaxLength       string `json:"term_max_length"`
	Type                Number `json:"type"`
	UpdateUser          Number `json:"update_user"`
	IsAPI               Bool   `json:"is_api"`
	IsApp               Bool   `json:"is_app"`
	IsAppJs             Bool   `json:"is_app_js"`
	IsAutoCreate        Bool   `json:"is_auto_create"`
	IsConfig            Bool   `json:"is_config"`
	IsDB                Bool   `json:"is_db"`
	IsEmbeddedDevice    Bool   `json:"is_embedded_device"`
	IsEmsPpc            Bool   `json:"is_ems_ppc"`
	IsEmsPpcXML         Bool   `json:"is_ems_ppc_xml"`
	IsEsp               Bool   `json:"is_esp"`
	IsIconfigJs         Bool   `json:"is_iconfig_js"`
	IsImportant         Bool   `json:"is_important"`
	IsInsightJs         Bool   `json:"is_insight_js"`
	IsInsightProperties Bool   `json:"is_insight_properties"`
	IsIscapp            Bool   `json:"is_iscapp"`
	IsIshapp            Bool   `json:"is_ishapp"`
	IsIsolarDesign      Bool   `json:"is_isolar_design"`
	IsLogger            Bool   `json:"is_logger"`
	IsLoggerConfigJs    Bool   `json:"is_logger_config_js"`
	IsMachineJs         Bool   `json:"is_machine_js"`
	IsMenu              Bool   `json:"is_menu"`
	IsNewWeb            Bool   `json:"is_new_web"`
	IsPoint             Bool   `json:"is_point"`
	IsQuerytoolJs       Bool   `json:"is_querytool_js"`
	IsRichtext          Bool   `json:"is_richtext"`
	IsSasapp            Bool   `json:"is_sasapp"`
	IsScreenJs          Bool   `json:"is_screen_js"`
	IsScreenProperties  Bool   `json:"is_screen_properties"`
	IsScuProperties     Bool   `json:"is_scu_properties"`
	IsScuXML            Bool   `json:"is_scu_xml"`
	IsStandard          Bool   `json:"is_standard"`
	IsTerm              Bool   `json:"is_term"`
	IsWebJs             Bool   `json:"is_web_js"`
	IsWebProperties     Bool   `json:"is_web_properties"`
	IsWinet             Bool   `json:"is_winet"`
	Scenarios           string `json:"scenarios"`
	Background          string `json:"background"`
	Meaning             string `json:"meaning"`
	Remark              string `json:"remark"`
	ValueEnUs           string `json:"value_en_us"`
	Value               string `json:"value"`
	ValueDeDe           string `json:"value_de_de"`
	ValueEsEs           string `json:"value_es_es"`
	ValueFrFr           string `json:"value_fr_fr"`
	ValueIDID           string `json:"value_id_id"`
	ValueItIt           string `json:"value_it_it"`
	ValueJaJp           string `json:"value_ja_jp"`
	ValueKoKr           string `json:"value_ko_kr"`
	ValueNlNl           string `json:"value_nl_nl"`
	ValuePlPl           string `json:"value_pl_pl"`
	ValuePtBr           string `json:"value_pt_br"`
	ValuePtPt           string `json:"value_pt_pt"`
	ValueTrTr           string `json:"value_tr_tr"`
	ValueUkUa           string `json:"value_uk_ua"`
	ValueViVn           string `json:"value_vi_vn"`
	ValueZhTw           string `json:"value_zh_tw"`
}

type AppServiceGetSungwsGlobalConfigCacheOutput struct {
	Config map[string]AppServiceGetSungwsGlobalConfigCacheConfig `json:"config"`
}

type AppServiceGetSysMsgOutput = []AppServiceGetSysMsgOutputItem

type AppServiceGetSysMsgOutputItem struct {
	MsgId           Number          `json:"msg_id"`
	CreateTime      string          `json:"create_time"`
	PublishTime     string          `json:"publish_time"`
	StartTime       string          `json:"start_time"`
	EndTime         string          `json:"end_time"`
	Ispublish       Bool            `json:"ispublish"`
	UserName        string          `json:"user_name"`
	UserId          Number          `json:"user_id"`
	MsgUserIds      string          `json:"msg_user_ids"`
	MsgLevel        Number          `json:"msg_level"`
	MsgTitleEnUs    string          `json:"msg_title_en_us"`
	MsgContentsEnUs string          `json:"msg_contents_en_us"`
	TypeId          Number          `json:"type_id"`
	BusinessId      Number          `json:"business_id"`
	ClickNum        Number          `json:"click_num"`
	RemindType      Number          `json:"remind_type"`
	OperateType     Number          `json:"operate_type"`
	OperateURL      string          `json:"operate_url"`
	AttachNames     json.RawMessage `json:"attach_names"`
	AttachPath      json.RawMessage `json:"attach_path"`
	MsgContents     string          `json:"msg_contents"`
	MsgContentsDeDe string          `json:"msg_contents_de_de"`
	MsgContentsEsEs string          `json:"msg_contents_es_es"`
	MsgContentsFrFr string          `json:"msg_contents_fr_fr"`
	MsgContentsIDID string          `json:"msg_contents_id_id"`
	MsgContentsItIt string          `json:"msg_contents_it_it"`
	MsgContentsJaJp string          `json:"msg_contents_ja_jp"`
	MsgContentsKoKr string          `json:"msg_contents_ko_kr"`
	MsgContentsNlNl string          `json:"msg_contents_nl_nl"`
	MsgContentsPlPl string          `json:"msg_contents_pl_pl"`
	MsgContentsPtBr string          `json:"msg_contents_pt_br"`
	MsgContentsPtPt string          `json:"msg_contents_pt_pt"`
	MsgContentsTrTr string          `json:"msg_contents_tr_tr"`
	MsgContentsViVn string          `json:"msg_contents_vi_vn"`
	MsgContentsZhTw string          `json:"msg_contents_zh_tw"`
	MsgTitle        string          `json:"msg_title"`
	MsgTitleDeDe    string          `json:"msg_title_de_de"`
	MsgTitleEsEs    string          `json:"msg_title_es_es"`
	MsgTitleFrFr    string          `json:"msg_title_fr_fr"`
	MsgTitleIDID    string          `json:"msg_title_id_id"`
	MsgTitleItIt    string          `json:"msg_title_it_it"`
	MsgTitleJaJp    string          `json:"msg_title_ja_jp"`
	MsgTitleKoKr    string          `json:"msg_title_ko_kr"`
	MsgTitleNlNl    string          `json:"msg_title_nl_nl"`
	MsgTitlePlPl    string          `json:"msg_title_pl_pl"`
	MsgTitlePtBr    string          `json:"msg_title_pt_br"`
	MsgTitlePtPt    string          `json:"msg_title_pt_pt"`
	MsgTitleTrTr    string          `json:"msg_title_tr_tr"`
	MsgTitleViVn    string          `json:"msg_title_vi_vn"`
	MsgTitleZhTw    string          `json:"msg_title_zh_tw"`
}

type AppServiceGetTemplateListOutput struct {
	PageList []AppServiceGetTemplateListTemplate `json:"pageList"`
	RowCount Number                              `json:"rowCount"`
}

type AppServiceGetTemplateListTemplate struct {
	TemplateId   Number `json:"template_id"`
	TemplateName string `json:"template_name"`
	UpdateTime   string `json:"update_time"`
}

type AppServiceGetUpTimePointOutput struct {
	PointTimeRelation []AppServiceGetUpTimePointOutputPointTimeRelationItem `json:"point_time_relation"`
}

type AppServiceGetUpTimePointOutputPointTimeRelationItem struct {
	UpTimePointId Number                                                             `json:"up_time_point_id"`
	Is24Hour      Bool                                                               `json:"is_24_hour"`
	PointList     []AppServiceGetUpTimePointOutputPointTimeRelationItemPointListItem `json:"point_list"`
}

type AppServiceGetUpTimePointOutputPointTimeRelationItemPointListItem struct {
	PointId  Number `json:"point_id"`
	TimeType Number `json:"time_type"`
}

type AppServiceGetUserListOutput = []AppServiceGetUserListOutputItem

type AppServiceGetUserListOutputItem struct {
	Email       string          `json:"email"`
	Mobletel    json.RawMessage `json:"mobletel"`
	Useraccount string          `json:"useraccount"`
	Userid      Number          `json:"userid"`
	Username    string          `json:"username"`
}

type AppServiceGetUserPsOrderListOutput struct {
	CurPage    Number            `json:"curPage"`
	IsMore     Bool              `json:"isMore"`
	PageList   []json.RawMessage `json:"pageList"`
	RowCount   Number            `json:"rowCount"`
	Size       Number            `json:"size"`
	StartIndex json.RawMessage   `json:"startIndex"`
	TotalPage  json.RawMessage   `json:"totalPage"`
}

type AppServiceListOssFilesInput struct {
	Prefix string `json:"prefix"`
}

type AppServiceLoginInput struct {
	UserAccount  string `json:"user_account"`
	UserPassword string `json:"user_password"`
}

type AppServiceLoginOutput struct {
	ErrTimes                     string                                `json:"err_times"`
	LoginState                   string                                `json:"login_state"`
	Msg                          string                                `json:"msg"`
	RemainTimes                  string                                `json:"remain_times"`
	AcceptOrderNum               Number                                `json:"accept_order_num"`
	BackgroundColor              Number                                `json:"background_color"`
	CountryId                    string                                `json:"countryid"`
	CreateDate                   string                                `json:"createdate"`
	CreateUserId                 string                                `json:"createuserid"`
	CurrentOrderNum              Number                                `json:"current_order_num"`
	DisableTime                  string                                `json:"disable_time"`
	Email                        string                                `json:"email"`
	EnglishName                  json.RawMessage                       `json:"englishname"`
	GcjLatitude                  Number                                `json:"gcj_latitude"`
	GcjLongitude                 Number                                `json:"gcj_longitude"`
	ImToken                      json.RawMessage                       `json:"im_token"`
	IsDST                        Bool                                  `json:"isDST"`
	IsAfsFlag                    Bool                                  `json:"is_afs_flag"`
	IsAgreeGdpr                  Bool                                  `json:"is_agree_gdpr"`
	IsAu                         Bool                                  `json:"is_au"`
	IsCanModifyUserAccount       Bool                                  `json:"is_can_modify_user_account"`
	IsDisableMap                 Bool                                  `json:"is_disable_map"`
	IsGdpr                       Bool                                  `json:"is_gdpr"`
	IsHaveIm                     Bool                                  `json:"is_have_im"`
	IsNewVersion                 Bool                                  `json:"is_new_version"`
	IsOnline                     Bool                                  `json:"is_online"`
	IsOpenProtocol               Bool                                  `json:"is_open_protocol"`
	IsReceiveNotice              Bool                                  `json:"is_receive_notice"`
	IsSharePosition              Bool                                  `json:"is_share_position"`
	IsUploadLocation             Bool                                  `json:"is_upload_location"`
	IsUseSungrowBrand            Bool                                  `json:"is_use_sungrow_brand"`
	IsValidMobileEmail           Bool                                  `json:"is_valid_mobile_email"`
	Isdst                        Bool                                  `json:"isdst"`
	Jobs                         json.RawMessage                       `json:"jobs"`
	Language                     string                                `json:"language"`
	LoginFirstDate               string                                `json:"loginFirstDate"`
	LoginFirstDate2              string                                `json:"loginFristDate"`
	LoginLastDate                string                                `json:"loginLastDate"`
	LoginLastIP                  string                                `json:"loginLastIp"`
	LoginTimes                   Number                                `json:"loginTimes"`
	Logo                         json.RawMessage                       `json:"logo"`
	LogoHTTPSURL                 json.RawMessage                       `json:"logo_https_url"`
	MapType                      string                                `json:"map_type"`
	MinDate                      string                                `json:"min_date"`
	MobileTel                    json.RawMessage                       `json:"mobile_tel"`
	OrgId                        Number                                `json:"org_id"`
	OrgName                      string                                `json:"org_name"`
	OrgTimezone                  string                                `json:"org_timezone"`
	PasswordIsSimple             Number                                `json:"password_is_simple"`
	PhotoId                      json.RawMessage                       `json:"photo_id"`
	PhotoURL                     json.RawMessage                       `json:"photo_url"`
	Privileges                   []AppServiceLoginOutputPrivilegesItem `json:"privileges"`
	RoleId                       string                                `json:"role_id"`
	SecondaryOrgIds              []json.RawMessage                     `json:"secondaryOrgIds"`
	ServerTel                    string                                `json:"server_tel"`
	ServiceVersion               string                                `json:"service_version"`
	Sex                          string                                `json:"sex"`
	Stylename                    string                                `json:"stylename"`
	TimeZone                     string                                `json:"timeZone"`
	Timezone                     string                                `json:"timezone"`
	Timezoneid                   string                                `json:"timezoneid"`
	Toggleflag                   string                                `json:"toggleflag"`
	Token                        string                                `json:"token"`
	UnlockLaveMinute             Number                                `json:"unlock_lave_minute"`
	UploadTime                   json.RawMessage                       `json:"upload_time"`
	UserAccount                  string                                `json:"user_account"`
	UserAccountModifyCount       Number                                `json:"user_account_modify_count"`
	UserAccountModifyRemainTimes Number                                `json:"user_account_modify_remain_times"`
	UserDealerOrgCode            json.RawMessage                       `json:"user_dealer_org_code"`
	UserId                       string                                `json:"user_id"`
	UserLevel                    string                                `json:"user_level"`
	UserMasterOrgId              Number                                `json:"user_master_org_id"`
	UserMasterOrgName            string                                `json:"user_master_org_name"`
	UserMasterOrgTimeZoneId      string                                `json:"user_master_org_time_zone_id"`
	UserMasterOrgTimeZoneName    string                                `json:"user_master_org_time_zone_name"`
	UserName                     string                                `json:"user_name"`
	UserRoleIdList               []string                              `json:"user_role_id_list"`
	UserTelNationCode            json.RawMessage                       `json:"user_tel_nation_code"`
	UserauthorURL                []json.RawMessage                     `json:"userauthorURL"`
	Userauthorbutto              []string                              `json:"userauthorbutto"`
	Userdesc                     json.RawMessage                       `json:"userdesc"`
	Userpassword                 string                                `json:"userpassword"`
	Validflag                    string                                `json:"validflag"`
	Voice                        string                                `json:"voice"`
	Welcometext                  string                                `json:"welcometext"`
	Wgs84Latitude                Number                                `json:"wgs84_latitude"`
	Wgs84Longitude               Number                                `json:"wgs84_longitude"`
	WorkTel                      json.RawMessage                       `json:"work_tel"`
}

type AppServiceLoginOutputPrivilegesItem struct {
	FatherId        Number          `json:"father_id"`
	IconURL         json.RawMessage `json:"icon_url"`
	IsOpen          Bool            `json:"is_open"`
	IsThirdPlatform Bool            `json:"is_third_platform"`
	MenuCode        string          `json:"menu_code"`
	MenuLevel       Number          `json:"menu_level"`
	MenuName        string          `json:"menu_name"`
	MenuOrder       json.RawMessage `json:"menu_order"`
	MenuType        string          `json:"menu_type"`
	MenuURL         string          `json:"menu_url"`
	PrivilegeId     Number          `json:"privilege_id"`
	RoleId          Number          `json:"role_id"`
	URLTarget       string          `json:"url_target"`
	VueIcon         json.RawMessage `json:"vue_icon"`
	VuePath         json.RawMessage `json:"vue_path"`
}

type AppServicePowerDevicePointListOutput struct {
	PageDataList []AppServicePowerDevicePointListPoint `json:"pageDataList"`
	CurrentPage  Number                                `json:"currentPage"`
	PageSize     Number                                `json:"pageSize"`
	TotalCounts  Number                                `json:"totalCounts"`
	TotalPages   Number                                `json:"totalPages"`
}

type AppServicePowerDevicePointListPoint struct {
	CreateTime   string  `json:"create_time"`
	DeviceType   Number  `json:"device_type"`
	Id           Number  `json:"id"`
	Period       Number  `json:"period"`
	PointId      PointID `json:"point_id"`
	PointName    string  `json:"point_name"`
	PointNameNew string  `json:"point_name_new"`
	TypeName     string  `json:"type_name"`
}

type AppServicePsForcastInfoInput struct {
	PsId Number `json:"ps_id"`
}

type AppServicePsForcastInfoOutput struct {
	AreaForecastList []AppServicePsForcastInfoOutputAreaForecastListItem `json:"areaForcastList"`
	StationsCityCode []AppServicePsForcastInfoOutputStationsCityCodeItem `json:"stationsCityCode"`
}

type AppServicePsForcastInfoOutputAreaForecastListItem struct {
	DateTime          string `json:"date_time"`
	City              string `json:"city"`
	Chill             Number `json:"chill"`
	Code              Number `json:"code"`
	CodeName          string `json:"code_name"`
	Direction         Number `json:"direction"`
	HighF             Number `json:"high"`
	HighC             Number `json:"highc"`
	Humidity          Number `json:"humidity"`
	LowF              Number `json:"low"`
	LowC              Number `json:"lowc"`
	Pressure          Number `json:"pressure"`
	Rising            Bool   `json:"rising"`
	Speed             Number `json:"speed"`
	SpeedUnit         string `json:"speed_unit"`
	SpeedOriginal     Number `json:"speed_original"`
	SpeedOriginalUnit string `json:"speed_original_unit"`
	Sunrise           string `json:"sunrise"`
	Sunset            string `json:"sunset"`
	Visibility        Number `json:"visibility"`
	WeatherDesc       string `json:"weather_desc"`
	WeatherURL        string `json:"weather_url"`
	PsKnowledge       string `json:"ps_knowledge"`
}

type AppServicePsForcastInfoOutputStationsCityCodeItem struct {
	PsId   Number `json:"ps_id"`
	PsName string `json:"ps_name"`
	City   string `json:"city"`
}

type AppServicePsHourPointsValueInput struct {
	PsId Number `json:"ps_id"`
}

type AppServicePsHourPointsValueOutput struct {
	P24001List []Number `json:"p24001List"`
	P24001Unit string   `json:"p24001_unit"`
	P24004List []Number `json:"p24004List"`
	P24004Unit string   `json:"p24004_unit"`
	P83002List []Number `json:"p83002List"`
	P83002Unit string   `json:"p83002_unit"`
	P83012List []Number `json:"p83012List"`
	P83012Unit string   `json:"p83012_unit"`
	P83022List []Number `json:"p83022List"`
	P83022Unit string   `json:"p83022_unit"`
	P83033List []Number `json:"p83033List"`
	P83033Unit string   `json:"p83033_unit"`
	P83039List []Number `json:"p83039List"`
	P83039Unit string   `json:"p83039_unit"`
}

type AppServiceQueryAllPsIdAndNameOutput struct {
	PageList []AppServiceQueryAllPsIdAndNameOutputPageListItem `json:"pageList"`
}

type AppServiceQueryAllPsIdAndNameOutputPageListItem struct {
	PsId   Number `json:"ps_id"`
	PsName string `json:"ps_name"`
}

type AppServiceQueryBatchCreatePsTaskListOutput struct {
	TaskList []json.RawMessage `json:"task_list"`
}

type AppServiceQueryDeviceInfoForAppInput struct {
	DeviceSn string `json:"device_sn,omitempty"`
	Uuid     string `json:"uuid,omitempty"`
}

type AppServiceQueryDeviceInfoForAppOutput struct {
	DeviceModelList         []AppServiceQueryDeviceInfoForAppOutputDeviceModelListItem         `json:"deviceModelList"`
	DevicePropertyValueList []AppServiceQueryDeviceInfoForAppOutputDevicePropertyValueListItem `json:"devicePropertyValueList"`
	SubTypeList             []AppServiceQueryDeviceInfoForAppOutputSubTypeListItem             `json:"subTypeList"`
	PsKey                   string                                                             `json:"ps_key"`
	PsId                    Number                                                             `json:"ps_id"`
	DeviceType              Number                                                             `json:"device_type"`
	DeviceCode              Number                                                             `json:"device_code"`
	ChannelId               Number                                                             `json:"chnnl_id"`
	PsName                  string                                                             `json:"ps_name"`
	ArmVersion              json.RawMessage                                                    `json:"arm_version"`
	BatVersion              string                                                             `json:"bat_version"`
	BatteryVersion          json.RawMessage                                                    `json:"battery_version"`
	CommandStatus           Number                                                             `json:"command_status"`
	CommunicationDevUUID    Number                                                             `json:"communication_dev_uuid"`
	CountryId               Number                                                             `json:"country_id"`
	CpldVersion             json.RawMessage                                                    `json:"cpld_version"`
	DataFlagDetail          Number                                                             `json:"data_flag_detail"`
	DevFaultStatus          Number                                                             `json:"dev_fault_status"`
	DevStatus               Number                                                             `json:"dev_status"`
	DeviceArea              string                                                             `json:"device_area"`
	DeviceAreaName          string                                                             `json:"device_area_name"`
	DeviceFactoryId         json.RawMessage                                                    `json:"device_factory_id"`
	DeviceModel             string                                                             `json:"device_model"`
	DeviceModelCode         string                                                             `json:"device_model_code"`
	DeviceModelId           Number                                                             `json:"device_model_id"`
	DeviceName              string                                                             `json:"device_name"`
	DeviceProSn             string                                                             `json:"device_pro_sn"`
	DeviceStatus            Number                                                             `json:"device_status"`
	FactoryName             string                                                             `json:"factory_name"`
	GridTypeId              Number                                                             `json:"grid_type_id"`
	InstallerDevFaultStatus Number                                                             `json:"installer_dev_fault_status"`
	InverterModelType       Number                                                             `json:"inverter_model_type"`
	IsCountryCheck          Bool                                                               `json:"is_country_check"`
	IsEnable                Bool                                                               `json:"is_enable"`
	IsG2point5Module        Bool                                                               `json:"is_g2point5_module"`
	IsHaveversion           Bool                                                               `json:"is_haveversion"`
	IsInit                  Bool                                                               `json:"is_init"`
	IsNeedModbusAddress     Bool                                                               `json:"is_need_modbus_address"`
	IsReadSet               Bool                                                               `json:"is_read_set"`
	IsReplacing             Bool                                                               `json:"is_replacing"`
	IsReset                 Bool                                                               `json:"is_reset"`
	IsSupportParamSet       Bool                                                               `json:"is_support_param_set"`
	IsSupportRemoteUpgrade  Bool                                                               `json:"is_support_remote_upgrade"`
	IsThirdParty            Bool                                                               `json:"is_third_party"`
	Latitude                Number                                                             `json:"latitude"`
	LcdVersion              string                                                             `json:"lcd_version"`
	LoggerCode              Number                                                             `json:"logger_code"`
	Longitude               Number                                                             `json:"longitude"`
	MVersion                string                                                             `json:"m_version"`
	MachineVersion          json.RawMessage                                                    `json:"machine_version"`
	MasterNodeVersion       json.RawMessage                                                    `json:"master_node_version"`
	McuVersion              json.RawMessage                                                    `json:"mcu_version"`
	MdspVersion             string                                                             `json:"mdsp_version"`
	ModelTechList           []json.RawMessage                                                  `json:"modelTechList"`
	NodeTimestamps          json.RawMessage                                                    `json:"node_timestamps"`
	OwnerDevFaultStatus     Number                                                             `json:"owner_dev_fault_status"`
	P2                      json.RawMessage                                                    `json:"p2"`
	P24                     json.RawMessage                                                    `json:"p24"`
	PsShortName             string                                                             `json:"ps_short_name"`
	PvdVersion              json.RawMessage                                                    `json:"pvd_version"`
	SdspVersion             string                                                             `json:"sdsp_version"`
	Sn                      string                                                             `json:"sn"`
	TempVersion             json.RawMessage                                                    `json:"temp_version"`
	TypeName                string                                                             `json:"type_name"`
	UpUUID                  Number                                                             `json:"up_uuid"`
	UpgradeVersion          json.RawMessage                                                    `json:"upgrade_version"`
	UUID                    Number                                                             `json:"uuid"`
	Version1                string                                                             `json:"version1"`
	Version2                string                                                             `json:"version2"`
	Version3                string                                                             `json:"version3"`
	Version4                string                                                             `json:"version4"`
	Version5                string                                                             `json:"version5"`
	Version6                string                                                             `json:"version6"`
	Version7                string                                                             `json:"version7"`
	Version8                string                                                             `json:"version8"`
	Version9                string                                                             `json:"version9"`
	Version10               string                                                             `json:"version10"`
	Version11               string                                                             `json:"version11"`
	Version12               string                                                             `json:"version12"`
}

type AppServiceQueryDeviceInfoForAppOutputDeviceModelListItem struct {
	ModelId         Number `json:"model_id"`
	DeviceModel     string `json:"device_model"`
	DeviceModelCode string `json:"device_model_code"`
}

type AppServiceQueryDeviceInfoForAppOutputDevicePropertyValueListItem struct {
	PropertyCode   Number `json:"property_code"`
	UUID           string `json:"uuid"`
	DeviceType     Number `json:"device_type"`
	PropertyName   string `json:"property_name"`
	PropertyValue  string `json:"property_value"`
	PropertyDefVal string `json:"property_def_val"`
}

type AppServiceQueryDeviceInfoForAppOutputSubTypeListItem struct {
	CodeValue    string `json:"code_value"`
	CodeName     string `json:"code_name"`
	CodeTypeName string `json:"code_type_name"`
}

type AppServiceQueryDeviceInfoInput struct {
	DeviceSn string `json:"device_sn,omitempty"`
	Uuid     string `json:"uuid,omitempty"`
}

type AppServiceQueryDeviceInfoOutput struct {
	DeviceModelList         []AppServiceQueryDeviceInfoOutputDeviceModelListItem         `json:"deviceModelList"`
	DevicePropertyValueList []AppServiceQueryDeviceInfoOutputDevicePropertyValueListItem `json:"devicePropertyValueList"`
	PsKey                   string                                                       `json:"ps_key"`
	PsId                    Number                                                       `json:"ps_id"`
	DeviceType              Number                                                       `json:"device_type"`
	DeviceCode              Number                                                       `json:"device_code"`
	ChannelId               Number                                                       `json:"chnnl_id"`
	PsName                  string                                                       `json:"ps_name"`
	PsShortName             string                                                       `json:"ps_short_name"`
	ArmVersion              json.RawMessage                                              `json:"arm_version"`
	BatVersion              string                                                       `json:"bat_version"`
	BatteryVersion          json.RawMessage                                              `json:"battery_version"`
	CommandStatus           Number                                                       `json:"command_status"`
	CommunicationDevUUID    Number                                                       `json:"communication_dev_uuid"`
	CountryId               Number                                                       `json:"country_id"`
	CpldVersion             json.RawMessage                                              `json:"cpld_version"`
	DataFlagDetail          Number                                                       `json:"data_flag_detail"`
	DevFaultStatus          Number                                                       `json:"dev_fault_status"`
	DevStatus               Number                                                       `json:"dev_status"`
	DeviceArea              string                                                       `json:"device_area"`
	DeviceAreaName          string                                                       `json:"device_area_name"`
	DeviceFactoryId         json.RawMessage                                              `json:"device_factory_id"`
	DeviceModel             string                                                       `json:"device_model"`
	DeviceModelCode         string                                                       `json:"device_model_code"`
	DeviceModelId           Number                                                       `json:"device_model_id"`
	DeviceName              string                                                       `json:"device_name"`
	DeviceProSn             string                                                       `json:"device_pro_sn"`
	DeviceStatus            Number                                                       `json:"device_status"`
	FactoryName             string                                                       `json:"factory_name"`
	GridTypeId              Number                                                       `json:"grid_type_id"`
	InstallerDevFaultStatus Number                                                       `json:"installer_dev_fault_status"`
	InverterModelType       Number                                                       `json:"inverter_model_type"`
	IsCountryCheck          Bool                                                         `json:"is_country_check"`
	IsEnable                Bool                                                         `json:"is_enable"`
	IsG2point5Module        Bool                                                         `json:"is_g2point5_module"`
	IsHaveversion           Bool                                                         `json:"is_haveversion"`
	IsInit                  Bool                                                         `json:"is_init"`
	IsNeedModbusAddress     Bool                                                         `json:"is_need_modbus_address"`
	IsReadSet               Bool                                                         `json:"is_read_set"`
	IsReplacing             Bool                                                         `json:"is_replacing"`
	IsReset                 Bool                                                         `json:"is_reset"`
	IsSupportParamSet       Bool                                                         `json:"is_support_param_set"`
	IsSupportRemoteUpgrade  Bool                                                         `json:"is_support_remote_upgrade"`
	IsThirdParty            Bool                                                         `json:"is_third_party"`
	Latitude                Number                                                       `json:"latitude"`
	LcdVersion              string                                                       `json:"lcd_version"`
	LoggerCode              Number                                                       `json:"logger_code"`
	Longitude               Number                                                       `json:"longitude"`
	MVersion                string                                                       `json:"m_version"`
	MachineVersion          json.RawMessage                                              `json:"machine_version"`
	MasterNodeVersion       json.RawMessage                                              `json:"master_node_version"`
	McuVersion              json.RawMessage                                              `json:"mcu_version"`
	MdspVersion             string                                                       `json:"mdsp_version"`
	ModelTechList           []json.RawMessage                                            `json:"modelTechList"`
	NodeTimestamps          json.RawMessage                                              `json:"node_timestamps"`
	OwnerDevFaultStatus     Number                                                       `json:"owner_dev_fault_status"`
	P2                      json.RawMessage                                              `json:"p2"`
	P24                     json.RawMessage                                              `json:"p24"`
	PvdVersion              json.RawMessage                                              `json:"pvd_version"`
	SdspVersion             string                                                       `json:"sdsp_version"`
	Sn                      string                                                       `json:"sn"`
	SubTypeList             []json.RawMessage                                            `json:"subTypeList"`
	TempVersion             json.RawMessage                                              `json:"temp_version"`
	TypeName                string                                                       `json:"type_name"`
	UpUUID                  Number                                                       `json:"up_uuid"`
	UpgradeVersion          json.RawMessage                                              `json:"upgrade_version"`
	UUID                    Number                                                       `json:"uuid"`
	Version1                string                                                       `json:"version1"`
	Version10               string                                                       `json:"version10"`
	Version11               string                                                       `json:"version11"`
	Version12               string                                                       `json:"version12"`
	Version2                string                                                       `json:"version2"`
	Version3                string                                                       `json:"version3"`
	Version4                string                                                       `json:"version4"`
	Version5                string                                                       `json:"version5"`
	Version6                string                                                       `json:"version6"`
	Version7                string                                                       `json:"version7"`
	Version8                string                                                       `json:"version8"`
	Version9                string                                                       `json:"version9"`
}

type AppServiceQueryDeviceInfoOutputDeviceModelListItem struct {
	DeviceModel     string `json:"device_model"`
	DeviceModelCode string `json:"device_model_code"`
	ModelId         Number `json:"model_id"`
}

type AppServiceQueryDeviceInfoOutputDevicePropertyValueListItem struct {
	DeviceType     Number `json:"device_type"`
	PropertyCode   Number `json:"property_code"`
	PropertyDefVal string `json:"property_def_val"`
	PropertyName   string `json:"property_name"`
	PropertyValue  string `json:"property_value"`
	UUID           string `json:"uuid"`
}

type AppServiceQueryDeviceListByUserIdOutput struct {
	List     []json.RawMessage `json:"list"`
	RowCount Number            `json:"rowCount"`
}

type AppServiceQueryDeviceListDevice struct {
	PsKey                   string                                        `json:"ps_key"`
	PsId                    Number                                        `json:"ps_id"`
	DeviceType              Number                                        `json:"device_type"`
	DeviceCode              Number                                        `json:"device_code"`
	ChannelId               Number                                        `json:"chnnl_id"`
	Sn                      string                                        `json:"sn"`
	AlarmCount              Number                                        `json:"alarm_count"`
	CommandStatus           Number                                        `json:"command_status"`
	ComponentAmount         Number                                        `json:"component_amount"`
	DataFlag                Number                                        `json:"data_flag"`
	DataFlagDetail          Number                                        `json:"data_flag_detail"`
	DeviceArea              Number                                        `json:"device_area"`
	DeviceAreaName          string                                        `json:"device_area_name"`
	DeviceId                Number                                        `json:"device_id"`
	DeviceModelCode         string                                        `json:"device_model_code"`
	DeviceModelId           Number                                        `json:"device_model_id"`
	DeviceName              string                                        `json:"device_name"`
	DeviceStatus            Bool                                          `json:"device_status"`
	FaultCount              Number                                        `json:"fault_count"`
	FaultStatus             string                                        `json:"fault_status"`
	FunctionEnum            string                                        `json:"function_enum"`
	InstallerAlarmCount     Number                                        `json:"installer_alarm_count"`
	InstallerDevFaultStatus Number                                        `json:"installer_dev_fault_status"`
	InstallerFaultCount     Number                                        `json:"installer_fault_count"`
	InverterModelType       Number                                        `json:"inverter_model_type"`
	IsDeveloper             Bool                                          `json:"is_developer"`
	IsG2point5Module        Bool                                          `json:"is_g2point5_module"`
	IsInit                  Bool                                          `json:"is_init"`
	IsSecond                Bool                                          `json:"is_second"`
	IsSupportParamset       Bool                                          `json:"is_support_paramset"`
	NodeTimestamps          json.RawMessage                               `json:"node_timestamps"`
	OwnerAlarmCount         Number                                        `json:"owner_alarm_count"`
	OwnerDevFaultStatus     Number                                        `json:"owner_dev_fault_status"`
	OwnerFaultCount         Number                                        `json:"owner_fault_count"`
	Points                  json.RawMessage                               `json:"points"`
	RelState                Number                                        `json:"rel_state"`
	StringAmount            Number                                        `json:"string_amount"`
	TypeName                string                                        `json:"type_name"`
	UnitName                string                                        `json:"unit_name"`
	UUID                    Number                                        `json:"uuid"`
	UUIDIndexCode           string                                        `json:"uuid_index_code"`
	PointData               []AppServiceQueryDeviceListPointStruct        `json:"point_data"`
	PsTimezoneInfo          AppServiceQueryDeviceListDevicePsTimezoneInfo `json:"psTimezoneInfo"`
}

type AppServiceQueryDeviceListDevicePsTimezoneInfo struct {
	IsDst    Bool   `json:"is_dst"`
	TimeZone string `json:"time_zone"`
}

type AppServiceQueryDeviceListForAppInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceQueryDeviceListForAppOutput struct {
	PageList []AppServiceQueryDeviceListForAppOutputPageListItem `json:"pageList"`
	RowCount Number                                              `json:"rowCount"`
}

type AppServiceQueryDeviceListForAppOutputPageListItem struct {
	PsKey                   string          `json:"ps_key"`
	PsId                    Number          `json:"ps_id"`
	DeviceType              Number          `json:"device_type"`
	DeviceCode              Number          `json:"device_code"`
	ChannelId               Number          `json:"chnnl_id"`
	Sn                      string          `json:"sn"`
	FactoryName             string          `json:"factory_name"`
	AttrId                  Number          `json:"attr_id"`
	CommandStatus           Number          `json:"command_status"`
	ConnectState            Bool            `json:"connect_state"`
	DataFlag                Number          `json:"data_flag"`
	DataFlagDetail          Number          `json:"data_flag_detail"`
	DevFaultStatus          Number          `json:"dev_fault_status"`
	DevStatus               Bool            `json:"dev_status"`
	DeviceArea              string          `json:"device_area"`
	DeviceFactoryDate       string          `json:"device_factory_date"`
	DeviceId                Number          `json:"device_id"`
	DeviceModel             string          `json:"device_model"`
	DeviceModelCode         string          `json:"device_model_code"`
	DeviceModelId           Number          `json:"device_model_id"`
	DeviceName              string          `json:"device_name"`
	DeviceProSn             string          `json:"device_pro_sn"`
	DeviceState             Number          `json:"device_state"`
	DeviceSubType           json.RawMessage `json:"device_sub_type"`
	DeviceSubTypeName       json.RawMessage `json:"device_sub_type_name"`
	IsCountryCheck          Bool            `json:"is_country_check"`
	IsHasFunctionEnum       Bool            `json:"is_has_function_enum"`
	IsHasTheAbility         Bool            `json:"is_has_the_ability"`
	IsInit                  Bool            `json:"is_init"`
	IsReadSet               Bool            `json:"is_read_set"`
	IsReplacing             Bool            `json:"is_replacing"`
	IsReset                 Bool            `json:"is_reset"`
	IsSecond                Bool            `json:"is_second"`
	IsThirdParty            Bool            `json:"is_third_party"`
	InstallerDevFaultStatus Number          `json:"installer_dev_fault_status"`
	InverterModelType       Number          `json:"inverter_model_type"`
	ModuleUUID              Number          `json:"module_uuid"`
	OwnerDevFaultStatus     Number          `json:"owner_dev_fault_status"`
	P24                     json.RawMessage `json:"p24"`
	Posx                    json.RawMessage `json:"posx"`
	Posy                    json.RawMessage `json:"posy"`
	RelState                Bool            `json:"rel_state"`
	TypeName                string          `json:"type_name"`
	UUID                    Number          `json:"uuid"`
}

type AppServiceQueryDeviceListInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceQueryDeviceListOutput struct {
	PageList            []AppServiceQueryDeviceListDevice                  `json:"pageList"`
	DevCountByStatusMap AppServiceQueryDeviceListOutputDevCountByStatusMap `json:"dev_count_by_status_map"`
	DevCountByTypeMap   map[string]Number                                  `json:"dev_count_by_type_map"`
	DevTypeDefinition   map[string]string                                  `json:"dev_type_definition"`
	RowCount            Number                                             `json:"rowCount"`
}

type AppServiceQueryDeviceListOutputDevCountByStatusMap struct {
	FaultCount   Number `json:"fault_count"`
	OfflineCount Number `json:"offline_count"`
	RunCount     Number `json:"run_count"`
	WarningCount Number `json:"warning_count"`
}

type AppServiceQueryDeviceListPointStruct struct {
	TimeStamp              string  `json:"time_stamp"`
	PointId                PointID `json:"point_id"`
	PointName              string  `json:"point_name"`
	Value                  Number  `json:"value"`
	PointSign              string  `json:"point_sign"`
	Unit                   string  `json:"unit"`
	ValueDescription       string  `json:"value_description"`
	OrderId                Number  `json:"order_id"`
	PointGroupId           Number  `json:"point_group_id"`
	PointGroupName         string  `json:"point_group_name"`
	Relate                 Number  `json:"relate"`
	CodeId                 Number  `json:"code_id"`
	CodeIdOrderId          string  `json:"code_id_order_id"`
	CodeName               string  `json:"code_name"`
	DevPointLastUpdateTime string  `json:"dev_point_last_update_time"`
	IsPlatformDefaultUnit  Bool    `json:"is_platform_default_unit"`
	IsShow                 Bool    `json:"is_show"`
	OrderNum               Number  `json:"order_num"`
	PointGroupIdOrderId    Number  `json:"point_group_id_order_id"`
	ValIsFixed             Bool    `json:"val_is_fixd"`
	ValidSize              Number  `json:"valid_size"`
}

type AppServiceQueryDevicePointDayMonthYearDataListInput struct {
	PsKey     string `json:"ps_key"`
	DataPoint string `json:"data_point"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	DataType  string `json:"data_type"`
	QueryType string `json:"query_type"`
}

type AppServiceQueryDevicePointDayMonthYearDataListOutput = []AppServiceQueryDevicePointDayMonthYearDataListOutputItem

type AppServiceQueryDevicePointDayMonthYearDataListOutputItem struct {
	TimeStamp string `json:"time_stamp"`
}

type AppServiceQueryDevicePointMinuteDataListDataPoint struct {
	TimeStamp             string               `json:"time_stamp"`
	Points                map[string]UnitValue `json:"points"`
	IsPlatformDefaultUnit Bool                 `json:"is_platform_default_unit"`
}

type AppServiceQueryDevicePointMinuteDataListInput struct {
	PsKey          string `json:"ps_key"`
	DataPoint      string `json:"data_point"`
	StartTimeStamp string `json:"start_time_stamp"`
	EndTimeStamp   string `json:"end_time_stamp"`
	DataType       string `json:"data_type"`
	QueryType      string `json:"query_type"`
	Points         string `json:"points"`
}

type AppServiceQueryDevicePointMinuteDataListOutput struct {
	Data []AppServiceQueryDevicePointMinuteDataListDataPoint `json:"data"`
}

type AppServiceQueryDevicePointsDayMonthYearDataListInput struct {
	PsKey     string `json:"ps_key"`
	DataPoint string `json:"data_point"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	DataType  string `json:"data_type"`
	QueryType string `json:"query_type"`
	Points    string `json:"points"`
}

type AppServiceQueryDevicePointsDayMonthYearDataListOutput struct {
	One []AppServiceQueryDevicePointsDayMonthYearDataListOutputOneItem `json:"1"`
	Two []AppServiceQueryDevicePointsDayMonthYearDataListOutputTwoItem `json:"2"`
}

type AppServiceQueryDevicePointsDayMonthYearDataListOutputOneItem struct {
	TimeStamp string `json:"time_stamp"`
}

type AppServiceQueryDevicePointsDayMonthYearDataListOutputTwoItem struct {
	TimeStamp string `json:"time_stamp"`
}

type AppServiceQueryDeviceRealTimeDataByPsKeysInput struct {
	PsKeyList  string `json:"ps_key_list"`
	PsKeyList2 string `json:"ps_ke_list"`
}

type AppServiceQueryFaultTypeByDeviceOutput = []AppServiceQueryFaultTypeByDeviceOutputItem

type AppServiceQueryFaultTypeByDeviceOutputItem struct {
	FaultTypeCode     Number   `json:"fault_type_code"`
	FaultTypeCodeList []Number `json:"fault_type_code_list"`
	FaultTypeCode2    Number   `json:"faulttypecode"`
	DevFaultTypeCode  string   `json:"dev_fault_type_code"`
	FaultValue        string   `json:"faultvalue"`
	IsAllowOwnerView  Bool     `json:"is_allow_owner_view"`
}

type AppServiceQueryFaultTypeByDevicePageOutput struct {
	PageList   []AppServiceQueryFaultTypeByDevicePageOutputPageListItem `json:"pageList"`
	CurPage    Number                                                   `json:"curPage"`
	IsMore     Bool                                                     `json:"isMore"`
	RowCount   Number                                                   `json:"rowCount"`
	Size       Number                                                   `json:"size"`
	StartIndex Number                                                   `json:"startIndex"`
	TotalPage  Number                                                   `json:"totalPage"`
}

type AppServiceQueryFaultTypeByDevicePageOutputPageListItem struct {
	DevFaultTypeCode string `json:"dev_fault_type_code"`
	FaultTypeCode    Number `json:"fault_type_code"`
	FaultTypeCode2   Number `json:"faulttypecode"`
	FaultValue       string `json:"faultvalue"`
	IsAllowOwnerView Bool   `json:"is_allow_owner_view"`
}

type AppServiceQueryFirmwareFilesPageOutput struct {
	PageList []AppServiceQueryFirmwareFilesPageOutputPageListItem `json:"pageList"`
	Code     string                                               `json:"code"`
	RowCount Number                                               `json:"rowCount"`
}

type AppServiceQueryFirmwareFilesPageOutputPageListItem struct {
	FileId        Number `json:"file_id"`
	FileName      string `json:"file_name"`
	FileSize      Number `json:"file_size"`
	FileType      Number `json:"file_type"`
	UploadTime    string `json:"upload_time"`
	URL           string `json:"url"`
	Operation     Number `json:"operation"`
	OperationTime string `json:"operation_time"`
	OperatorId    string `json:"operator_id"`
	OperatorName  string `json:"operator_name"`
	System        string `json:"system"`
}

type AppServiceQueryInverterModelListOutput = []AppServiceQueryInverterModelListOutputItem

type AppServiceQueryInverterModelListOutputItem struct {
	DeviceModelId Number `json:"device_model_id"`
	DeviceModel   string `json:"device_model"`
	ModelCode     string `json:"model_code"`
}

type AppServiceQueryMutiPointDataListData = map[string]AppServiceQueryMutiPointDataListValue

type AppServiceQueryMutiPointDataListInput struct {
	PsId           Number `json:"ps_id"`
	StartTimeStamp string `json:"start_time_stamp"`
	EndTimeStamp   string `json:"end_time_stamp"`
	MinuteInterval Number `json:"minute_interval"`
	PsKeys         string `json:"ps_key"`
	Points         string `json:"points"`
}

type AppServiceQueryMutiPointDataListOutput struct {
	Data AppServiceQueryMutiPointDataListData `json:"data"`
}

type AppServiceQueryMutiPointDataListValue struct {
	Timestamp string                     `json:"timestamp"`
	PsKey     string                     `json:"ps_key"`
	Points    map[string]json.RawMessage `json:"points"`
}

type AppServiceQueryParamSettingTaskInput struct {
	TaskId string `json:"task_id"`
	Uuid   Number `json:"uuid"`
}

type AppServiceQueryParamSettingTaskOutput struct {
	TaskId         Number                                               `json:"task_id"`
	TaskName       string                                               `json:"task_name"`
	CommandStatus  Number                                               `json:"command_status"`
	CreateTime     string                                               `json:"create_time"`
	CreateTimeZone string                                               `json:"create_time_zone"`
	OverTime       string                                               `json:"over_time"`
	OverTimeZone   string                                               `json:"over_time_zone"`
	ParamList      []AppServiceQueryParamSettingTaskOutputParamListItem `json:"param_list"`
}

type AppServiceQueryParamSettingTaskOutputParamListItem struct {
	PointId        PointID `json:"point_id"`
	PointName      string  `json:"point_name"`
	Unit           string  `json:"unit"`
	SetValue       string  `json:"set_value"`
	SetPrecision   string  `json:"set_precision"`
	ReturnValue    string  `json:"return_value"`
	SetValName     string  `json:"set_val_name"`
	SetValNameVal  string  `json:"set_val_name_val"`
	CommandStatus  Number  `json:"command_status"`
	CreateTime     string  `json:"create_time"`
	CreateTimeZone string  `json:"create_time_zone"`
	UpdateTime     string  `json:"update_time"`
	UpdateTimeZone string  `json:"update_time_zone"`
	ParamCode      string  `json:"param_code"`
}

type AppServiceQueryPowerStationInfoInput struct {
	PsId Number `json:"ps_id"`
	Sn   string `json:"sn"`
}

type AppServiceQueryPowerStationInfoOutput struct {
	Images                CommonPowerStationImages `json:"images"`
	PsDirectOrgList       CommonPsDirectOrgList    `json:"ps_direct_org_list"`
	PsOrgInfo             CommonPsOrgInfo          `json:"ps_org_info"`
	SelectedOrgList       CommonSelectedOrgList    `json:"selectedOrgList"`
	SnDetailList          CommonSnDetailList       `json:"sn_detail_list"`
	LbsAreaCode           string                   `json:"LbsAreaCode"`
	LbsCountry            string                   `json:"LbsCountry"`
	AccessType            json.RawMessage          `json:"access_type"`
	AreaId                json.RawMessage          `json:"area_id"`
	ArrearsStatus         Number                   `json:"arrears_status"`
	BatteryType           Number                   `json:"battery_type"`
	CityCode              string                   `json:"city_code"`
	CityName              string                   `json:"city_name"`
	ComponentArea         json.RawMessage          `json:"component_area"`
	ComponentStatus       Number                   `json:"component_status"`
	ConnectType           Number                   `json:"connect_type"`
	ConnectTypeDesc       string                   `json:"connect_type_desc"`
	ContactName           string                   `json:"contact_name"`
	CountryId             Number                   `json:"country_id"`
	Description           string                   `json:"description"`
	DesignCapacity        Number                   `json:"design_capacity"`
	DesignCapacityBattery Number                   `json:"design_capacity_battery"`
	DistrictCode          string                   `json:"district_code"`
	DistrictName          string                   `json:"district_name"`
	DivisionCode          string                   `json:"division_code"`
	Email                 string                   `json:"email"`
	EnergyScheme          json.RawMessage          `json:"energy_scheme"`
	ExpectInstallDate     string                   `json:"expect_install_date"`
	GcjLatitude           Number                   `json:"gcj_latitude"`
	GcjLongitude          Number                   `json:"gcj_longitude"`
	GprsLatitude          Number                   `json:"gprs_latitude"`
	GprsLongitude         Number                   `json:"gprs_longitude"`
	GridLevel             json.RawMessage          `json:"grid_level"`
	InstallDate           string                   `json:"install_date"`
	InstallDateZone       string                   `json:"install_date_zone"`
	InverterCount         Number                   `json:"inverter_count"`
	InvestmentType        Number                   `json:"investment_type"`
	InvestmentTypeDesc    string                   `json:"investment_type_desc"`
	IsAgreeGdpr           Bool                     `json:"is_agree_gdpr"`
	IsGdpr                Bool                     `json:"is_gdpr"`
	IsNewVersion          Bool                     `json:"is_new_version"`
	IsOpenProtocol        Bool                     `json:"is_open_protocol"`
	IsPsCreateUser        Bool                     `json:"is_ps_create_user"`
	IsPsOwner             Bool                     `json:"is_ps_owner"`
	IsReceiveNotice       Bool                     `json:"is_receive_notice"`
	IsSharePosition       Bool                     `json:"is_share_position"`
	IsValidMobileEmail    Bool                     `json:"is_valid_mobile_email"`
	Latitude              Number                   `json:"latitude"`
	Longitude             Number                   `json:"longitude"`
	MapLatitude           Number                   `json:"map_latitude"`
	MapLongitude          Number                   `json:"map_longitude"`
	MlpeFlag              Bool                     `json:"mlpe_flag"`
	MobileTel             string                   `json:"moble_tel"`
	MobileTelBak          string                   `json:"moble_tel_bak"`
	ModuleModelId         json.RawMessage          `json:"module_model_id"`
	ModuleModelName       string                   `json:"module_model_name"`
	Nmi                   string                   `json:"nmi"`
	OperationBusName      string                   `json:"operation_bus_name"`
	OrgIndexCode          []string                 `json:"org_index_code"`
	OwnerContact          string                   `json:"owner_contact"`
	ParamIncomeUnit       Number                   `json:"param_income_unit"`
	ParamIncomeUnitName   string                   `json:"param_income_unit_name"`
	ProvinceCode          string                   `json:"province_code"`
	ProvinceName          string                   `json:"province_name"`
	PsBuildDate           string                   `json:"ps_build_date"`
	PsCountryId           Number                   `json:"ps_country_id"`
	PsCreateUserId        Number                   `json:"ps_create_user_id"`
	PsCurrentTimeZone     string                   `json:"ps_current_time_zone"`
	PsHolder              string                   `json:"ps_holder"`
	PsId                  Number                   `json:"ps_id"`
	PsInstalledPower      Number                   `json:"ps_installed_power"`
	PsKey                 string                   `json:"ps_key"`
	PsLocation            string                   `json:"ps_location"`
	PsName                string                   `json:"ps_name"`
	PsPrice               Number                   `json:"ps_price"`
	PsPriceKwh            Number                   `json:"ps_price_kwh"`
	PsType                Number                   `json:"ps_type"`
	PsTypeDesc            string                   `json:"ps_type_desc"`
	PsTypeName            string                   `json:"ps_type_name"`
	PsUserId              Number                   `json:"ps_user_id"`
	RecordCreateTime      string                   `json:"recore_create_time"`
	SafeStartDate         string                   `json:"safe_start_date"`
	SetUserOrg            Number                   `json:"set_user_org"`
	ShareType             Number                   `json:"share_type"`
	ShareUserType         json.RawMessage          `json:"share_user_type"`
	ShippingAddress       string                   `json:"shipping_address"`
	ShippingZipCode       string                   `json:"shipping_zip_code"`
	Sn                    string                   `json:"sn"`
	SummerTimeState       Bool                     `json:"summer_time_state"`
	SummerTimeZone        string                   `json:"summer_time_zone"`
	SummerTimeZoneId      Number                   `json:"summer_time_zone_id"`
	TimeZoneId            Number                   `json:"time_zone_id"`
	Timezone              string                   `json:"timezone"`
	UserAccount           string                   `json:"user_account"`
	UserCapacityStatus    Number                   `json:"user_capacity_status"`
	UserEnglishName       string                   `json:"user_english_name"`
	UserLanguage          string                   `json:"user_language"`
	UserMobileTel         string                   `json:"user_moble_tel"`
	UserName              string                   `json:"user_name"`
	UserTelNationCode     string                   `json:"user_tel_nation_code"`
	ValidFlag             Bool                     `json:"valid_flag"`
	WgsLatitude           Number                   `json:"wgs_latitude"`
	WgsLongitude          Number                   `json:"wgs_longitude"`
	ZipCode               string                   `json:"zip_code"`
}

type AppServiceQueryPsIdListOutput = []string

type AppServiceQueryPsNameByPsIdInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceQueryPsProfitInput struct {
	PsId     Number `json:"ps_id"`
	DateId   string `json:"date_id"`
	DateType string `json:"date_type"`
}

type AppServiceQueryPsProfitOutput struct {
	ActualList []AppServiceQueryPsProfitOutputActualListItem `json:"actual_list"`
	PlanList   []json.RawMessage                             `json:"plan_list"`
}

type AppServiceQueryPsProfitOutputActualListItem struct {
	DateId                   string          `json:"date_id"`
	UpdateTime               string          `json:"update_time"`
	NetPowerProfit           Number          `json:"net_power_profit"`
	SubsidyProfit            json.RawMessage `json:"subsidy_profit"`
	UsePowerProfit           Number          `json:"use_power_profit"`
	UsePowerByDiscountProfit Number          `json:"use_power_by_discount_profit"`
	TotalProfit              Number          `json:"total_profit"`
	NetPowerQuantityTotal    Number          `json:"net_power_quantity_total"`
	PowerQuantityTotal       Number          `json:"power_quantity_total"`
	UsePowerQuantityTotal    Number          `json:"use_power_quantity_total"`
	CuspNetPowerQuantity     json.RawMessage `json:"cusp_net_power_quantity"`
	CuspPowerQuantity        json.RawMessage `json:"cusp_power_quantity"`
	CuspUsePowerQuantity     json.RawMessage `json:"cusp_use_power_quantity"`
	FlatNetPowerQuantity     Number          `json:"flat_net_power_quantity"`
	FlatPowerQuantity        Number          `json:"flat_power_quantity"`
	FlatUsePowerQuantity     Number          `json:"flat_use_power_quantity"`
	PeakNetPowerQuantity     json.RawMessage `json:"peak_net_power_quantity"`
	PeakPowerQuantity        json.RawMessage `json:"peak_power_quantity"`
	PeakUsePowerQuantity     json.RawMessage `json:"peak_use_power_quantity"`
	ValleyNetPowerQuantity   json.RawMessage `json:"valley_net_power_quantity"`
	ValleyPowerQuantity      json.RawMessage `json:"valley_power_quantity"`
	ValleyUsePowerQuantity   json.RawMessage `json:"valley_use_power_quantity"`
}

type AppServiceQueryPsStructureListInput struct {
	PsId Number `json:"ps_id"`
}

type AppServiceQueryPsStructureListOutput = []AppServiceQueryPsStructureListOutputItem

type AppServiceQueryPsStructureListOutputItem struct {
	PsId          Number `json:"ps_id"`
	PsName        string `json:"ps_name"`
	PsKey         string `json:"ps_key"`
	DeviceName    string `json:"device_name"`
	DeviceType    Number `json:"device_type"`
	IsVirtualUnit Number `json:"is_virtual_unit"`
	UUID          Number `json:"uuid"`
	UpUUID        Number `json:"up_uuid"`
	UUIDIndexCode string `json:"uuid_index_code"`
}

type AppServiceQuerySysAdvancedParamInput struct {
	PsId2   Number `json:"psId"`
	CurPage Number `json:"curPage"`
	Size    Number `json:"pageSize"`
}

type AppServiceQueryUnitListOutput = []AppServiceQueryUnitListOutputItem

type AppServiceQueryUnitListOutputItem struct {
	UnitConvertId Number `json:"unit_conver_id"`
	UnitName      string `json:"unit_name"`
	UnitType      Number `json:"unit_type"`
	IsBasicUnit   Bool   `json:"is_basic_unit"`
	TargetUnit    string `json:"target_unit"`
}

type AppServiceQueryUserListOutput = []AppServiceQueryUserListOutputItem

type AppServiceQueryUserListOutputItem struct {
	UserId   Number `json:"user_id"`
	UserName string `json:"user_name"`
}

type AppServiceReportListDataList struct {
	DateId                               string          `json:"date_id"`
	PsId                                 Number          `json:"ps_id"`
	TimeStamp                            json.RawMessage `json:"time_stamp"`
	UpdateTime                           string          `json:"update_time"`
	DeviceName                           json.RawMessage `json:"device_name"`
	UUID                                 json.RawMessage `json:"uuid"`
	Co2Reduce                            Number          `json:"co2_reduce"`
	CitySubsidyCharge                    Number          `json:"city_subsidy_charge"`
	CitySubsidyChargeOriginalUnit        string          `json:"city_subsidy_charge_original_unit"`
	CitySubsidyChargeTran                Number          `json:"city_subsidy_charge_tran"`
	CitySubsidyChargeUnit                string          `json:"city_subsidy_charge_unit"`
	CountrySubsidyCharge                 Number          `json:"country_subsidy_charge"`
	CountrySubsidyChargeOriginalUnit     string          `json:"country_subsidy_charge_original_unit"`
	CountrySubsidyChargeTran             Number          `json:"country_subsidy_charge_tran"`
	CountrySubsidyChargeUnit             string          `json:"country_subsidy_charge_unit"`
	CountySubsidyCharge                  Number          `json:"county_subsidy_charge"`
	CountySubsidyChargeOriginalUnit      string          `json:"county_subsidy_charge_original_unit"`
	CountySubsidyChargeTran              Number          `json:"county_subsidy_charge_tran"`
	CountySubsidyChargeUnit              string          `json:"county_subsidy_charge_unit"`
	CuspCharge                           Number          `json:"cusp_charge"`
	CuspChargeOriginalUnit               string          `json:"cusp_charge_original_unit"`
	CuspChargeTran                       Number          `json:"cusp_charge_tran"`
	CuspChargeUnit                       string          `json:"cusp_charge_unit"`
	FlatCharge                           Number          `json:"flat_charge"`
	FlatChargeOriginalUnit               string          `json:"flat_charge_original_unit"`
	FlatChargeTran                       Number          `json:"flat_charge_tran"`
	FlatChargeUnit                       string          `json:"flat_charge_unit"`
	PeakCharge                           Number          `json:"peak_charge"`
	PeakChargeOriginalUnit               string          `json:"peak_charge_original_unit"`
	PeakChargeTran                       Number          `json:"peak_charge_tran"`
	PeakChargeUnit                       string          `json:"peak_charge_unit"`
	ProvinceSubsidyCharge                Number          `json:"province_subsidy_charge"`
	ProvinceSubsidyChargeOriginalUnit    string          `json:"province_subsidy_charge_original_unit"`
	ProvinceSubsidyChargeTran            Number          `json:"province_subsidy_charge_tran"`
	ProvinceSubsidyChargeUnit            string          `json:"province_subsidy_charge_unit"`
	ValleyCharge                         Number          `json:"valley_charge"`
	ValleyChargeOriginalUnit             string          `json:"valley_charge_original_unit"`
	ValleyChargeTran                     Number          `json:"valley_charge_tran"`
	ValleyChargeUnit                     string          `json:"valley_charge_unit"`
	NetPowerProfit                       Number          `json:"net_power_profit"`
	NetPowerProfitOriginalUnit           string          `json:"net_power_profit_original_unit"`
	NetPowerProfitTran                   Number          `json:"net_power_profit_tran"`
	NetPowerProfitUnit                   string          `json:"net_power_profit_unit"`
	SubsidyProfit                        Number          `json:"subsidy_profit"`
	SubsidyProfitOriginalUnit            string          `json:"subsidy_profit_original_unit"`
	SubsidyProfitTran                    Number          `json:"subsidy_profit_tran"`
	SubsidyProfitUnit                    string          `json:"subsidy_profit_unit"`
	TotalProfit                          Number          `json:"total_profit"`
	TotalProfitOriginalUnit              string          `json:"total_profit_original_unit"`
	TotalProfitTran                      Number          `json:"total_profit_tran"`
	TotalProfitUnit                      string          `json:"total_profit_unit"`
	UsePowerByDiscountProfit             Number          `json:"use_power_by_discount_profit"`
	UsePowerByDiscountProfitOriginalUnit string          `json:"use_power_by_discount_profit_original_unit"`
	UsePowerByDiscountProfitTran         Number          `json:"use_power_by_discount_profit_tran"`
	UsePowerByDiscountProfitUnit         string          `json:"use_power_by_discount_profit_unit"`
	UsePowerProfit                       Number          `json:"use_power_profit"`
	UsePowerProfitOriginalUnit           string          `json:"use_power_profit_original_unit"`
	UsePowerProfitTran                   Number          `json:"use_power_profit_tran"`
	UsePowerProfitUnit                   string          `json:"use_power_profit_unit"`
	CuspNetPowerQuantity                 Number          `json:"cusp_net_power_quantity"`
	CuspNetPowerQuantityTran             Number          `json:"cusp_net_power_quantity_tran"`
	CuspNetPowerQuantityUnit             string          `json:"cusp_net_power_quantity_unit"`
	CuspPowerQuantity                    Number          `json:"cusp_power_quantity"`
	CuspPowerQuantityTran                Number          `json:"cusp_power_quantity_tran"`
	CuspPowerQuantityUnit                string          `json:"cusp_power_quantity_unit"`
	CuspUsePowerQuantity                 Number          `json:"cusp_use_power_quantity"`
	CuspUsePowerQuantityTran             Number          `json:"cusp_use_power_quantity_tran"`
	CuspUsePowerQuantityUnit             string          `json:"cusp_use_power_quantity_unit"`
	FlatNetPowerQuantity                 Number          `json:"flat_net_power_quantity"`
	FlatNetPowerQuantityTran             Number          `json:"flat_net_power_quantity_tran"`
	FlatNetPowerQuantityUnit             string          `json:"flat_net_power_quantity_unit"`
	FlatPowerQuantity                    Number          `json:"flat_power_quantity"`
	FlatPowerQuantityTran                Number          `json:"flat_power_quantity_tran"`
	FlatPowerQuantityUnit                string          `json:"flat_power_quantity_unit"`
	FlatUsePowerQuantity                 Number          `json:"flat_use_power_quantity"`
	FlatUsePowerQuantityTran             Number          `json:"flat_use_power_quantity_tran"`
	FlatUsePowerQuantityUnit             string          `json:"flat_use_power_quantity_unit"`
	NetPowerQuantityTotal                Number          `json:"net_power_quantity_total"`
	NetPowerQuantityTotalTran            Number          `json:"net_power_quantity_total_tran"`
	NetPowerQuantityTotalUnit            string          `json:"net_power_quantity_total_unit"`
	PeakNetPowerQuantity                 Number          `json:"peak_net_power_quantity"`
	PeakNetPowerQuantityTran             Number          `json:"peak_net_power_quantity_tran"`
	PeakNetPowerQuantityUnit             string          `json:"peak_net_power_quantity_unit"`
	PeakPowerQuantity                    Number          `json:"peak_power_quantity"`
	PeakPowerQuantityTran                Number          `json:"peak_power_quantity_tran"`
	PeakPowerQuantityUnit                string          `json:"peak_power_quantity_unit"`
	PeakUsePowerQuantity                 Number          `json:"peak_use_power_quantity"`
	PeakUsePowerQuantityTran             Number          `json:"peak_use_power_quantity_tran"`
	PeakUsePowerQuantityUnit             string          `json:"peak_use_power_quantity_unit"`
	PowerQuantityTotal                   Number          `json:"power_quantity_total"`
	PowerQuantityTotalTran               Number          `json:"power_quantity_total_tran"`
	PowerQuantityTotalUnit               string          `json:"power_quantity_total_unit"`
	UsePowerQuantityTotal                Number          `json:"use_power_quantity_total"`
	UsePowerQuantityTotalTran            Number          `json:"use_power_quantity_total_tran"`
	UsePowerQuantityTotalUnit            string          `json:"use_power_quantity_total_unit"`
	ValleyNetPowerQuantity               Number          `json:"valley_net_power_quantity"`
	ValleyNetPowerQuantityTran           Number          `json:"valley_net_power_quantity_tran"`
	ValleyNetPowerQuantityUnit           string          `json:"valley_net_power_quantity_unit"`
	ValleyPowerQuantity                  Number          `json:"valley_power_quantity"`
	ValleyPowerQuantityTran              Number          `json:"valley_power_quantity_tran"`
	ValleyPowerQuantityUnit              string          `json:"valley_power_quantity_unit"`
	ValleyUsePowerQuantity               Number          `json:"valley_use_power_quantity"`
	ValleyUsePowerQuantityTran           Number          `json:"valley_use_power_quantity_tran"`
	ValleyUsePowerQuantityUnit           string          `json:"valley_use_power_quantity_unit"`
}

type AppServiceReportListInput struct {
	PsId       Number `json:"ps_id"`
	ReportType Number `json:"report_type"`
}

type AppServiceReportListOutput struct {
	MinDateId json.RawMessage                `json:"min_date_id"`
	Info      CommonReportInfo               `json:"info"`
	DataList  []AppServiceReportListDataList `json:"dataList"`
	Total     []AppServiceReportListDataList `json:"total"`
}

type AppServiceShowInverterByUnitOutput = []AppServiceShowInverterByUnitOutputItem

type AppServiceShowInverterByUnitOutputItem struct {
	AndName      string `json:"and_name"`
	AndUUID      Number `json:"and_uuid"`
	DeviceType   Number `json:"device_type"`
	InverterInfo string `json:"inverterinfo"`
	Name         string `json:"name"`
	UnitName     string `json:"unit_name"`
	UnitUUID     Number `json:"unit_uuid"`
}

type AppServiceStationsPointReportInput struct {
	Type string `json:"type"`
}

type AppServiceStationsPointReportOutput struct {
	List      []AppServiceStationsPointReportOutputListItem `json:"list"`
	MinDateId string                                        `json:"min_date_id"`
	RowCount  Number                                        `json:"rowCount"`
}

type AppServiceStationsPointReportOutputListItem struct {
	PsId           Number `json:"ps_id"`
	PsName         string `json:"ps_name"`
	PsShortName    string `json:"ps_short_name"`
	Co2            Number `json:"co2"`
	Coal           Number `json:"coal"`
	MaxPr          Number `json:"max_pr"`
	Meter          Number `json:"meter"`
	MinPr          Number `json:"min_pr"`
	P83018         Number `json:"p83018"`
	P83022         Number `json:"p83022"`
	P83023         Number `json:"p83023"`
	P83023Original Number `json:"p83023_original"`
	P83025         Number `json:"p83025"`
	P83033         Number `json:"p83033"`
	P83037         Number `json:"p83037"`
	P83038         Number `json:"p83038"`
	P83202         Number `json:"p83202"`
	ParamCo2       Number `json:"param_co2"`
	ParamCoal      Number `json:"param_coal"`
	ParamMeter     Number `json:"param_meter"`
	ParamNox       Number `json:"param_nox"`
	ParamPowder    Number `json:"param_powder"`
	ParamSo2       Number `json:"param_so2"`
	ParamTree      Number `json:"param_tree"`
	ParamWater     Number `json:"param_water"`
	Pr             Number `json:"pr"`
	PrramPr        Number `json:"prram_pr"`
	PrramPrValue   Number `json:"prram_pr_value"`
	So2            Number `json:"so2"`
	Tree           Number `json:"tree"`
}

type CommonDevice struct {
	PsKey                     string                   `json:"ps_key"`
	PsId                      Number                   `json:"ps_id"`
	DeviceType                Number                   `json:"device_type"`
	DeviceCode                Number                   `json:"device_code"`
	ChannelId                 Number                   `json:"chnnl_id"`
	PsName                    string                   `json:"ps_name"`
	PsStatus                  Bool                     `json:"ps_status"`
	PsIsNotInit               Bool                     `json:"ps_is_not_init"`
	IsBankPs                  Bool                     `json:"is_bank_ps"`
	IsTuv                     Bool                     `json:"is_tuv"`
	ValidFlag                 Bool                     `json:"valid_flag"`
	PsType                    Number                   `json:"ps_type"`
	PsCode                    string                   `json:"ps_code"`
	PsShortName               string                   `json:"ps_short_name"`
	PsTimezone                string                   `json:"ps_timezone"`
	PsFaultStatus             Number                   `json:"ps_fault_status"`
	PsHealthStatus            Number                   `json:"ps_health_status"`
	PsCountryId               Number                   `json:"ps_country_id"`
	PsHolder                  string                   `json:"ps_holder"`
	AlarmCount                Number                   `json:"alarm_count"`
	AlarmDevCount             Number                   `json:"alarm_dev_count"`
	AreaId                    string                   `json:"area_id"`
	AreaType                  Number                   `json:"area_type"`
	ArrearsStatus             Number                   `json:"arrears_status"`
	BuildDate                 string                   `json:"build_date"`
	ExpectInstallDate         string                   `json:"expect_install_date"`
	InstallDate               string                   `json:"install_date"`
	BuildStatus               Number                   `json:"build_status"`
	Description               string                   `json:"description"`
	DesignCapacity            Number                   `json:"design_capacity"`
	DesignCapacityUnit        string                   `json:"design_capacity_unit"`
	DesignCapacityVirgin      Number                   `json:"design_capacity_virgin"`
	EquivalentHour            UnitValue                `json:"equivalent_hour"`
	FaultAlarmOfflineDevCount Number                   `json:"fault_alarm_offline_dev_count"`
	FaultCount                Number                   `json:"fault_count"`
	FaultDevCount             Number                   `json:"fault_dev_count"`
	GcjLatitude               Number                   `json:"gcj_latitude"`
	GcjLongitude              Number                   `json:"gcj_longitude"`
	GprsLatitude              Number                   `json:"gprs_latitude"`
	GprsLongitude             Number                   `json:"gprs_longitude"`
	InstalledPowerMap         UnitValue                `json:"installed_power_map"`
	InstalledPowerVirgin      Number                   `json:"installed_power_virgin"`
	InstallerAlarmCount       Number                   `json:"installer_alarm_count"`
	InstallerFaultCount       Number                   `json:"installer_fault_count"`
	InstallerPsFaultStatus    Number                   `json:"installer_ps_fault_status"`
	JoinYearInitElec          Number                   `json:"join_year_init_elec"`
	Latitude                  Number                   `json:"latitude"`
	Location                  string                   `json:"location"`
	Longitude                 Number                   `json:"longitude"`
	MapLatitude               Number                   `json:"map_latitude"`
	MapLongitude              Number                   `json:"map_longitude"`
	MlpeFlag                  Bool                     `json:"mlpe_flag"`
	Nmi                       string                   `json:"nmi"`
	OfflineDevCount           Number                   `json:"offline_dev_count"`
	OperateYear               string                   `json:"operate_year"`
	OperationBusName          string                   `json:"operation_bus_name"`
	OwnerAlarmCount           Number                   `json:"owner_alarm_count"`
	OwnerFaultCount           Number                   `json:"owner_fault_count"`
	OwnerPsFaultStatus        Number                   `json:"owner_ps_fault_status"`
	Producer                  string                   `json:"producer"`
	RecordCreateTime          string                   `json:"recore_create_time"`
	SafeStartDate             string                   `json:"safe_start_date"`
	ShareType                 Number                   `json:"share_type"`
	ShippingAddress           string                   `json:"shipping_address"`
	ShippingZipCode           string                   `json:"shipping_zip_code"`
	SysScheme                 Number                   `json:"sys_scheme"`
	WgsLatitude               Number                   `json:"wgs_latitude"`
	WgsLongitude              Number                   `json:"wgs_longitude"`
	ZipCode                   string                   `json:"zip_code"`
	Images                    CommonPowerStationImages `json:"images"`
	P83022y                   string                   `json:"p83022y"`
	P83046                    Number                   `json:"p83046"`
	P83048                    Number                   `json:"p83048"`
	P83049                    Number                   `json:"p83049"`
	P83050                    Number                   `json:"p83050"`
	P83051                    Number                   `json:"p83051"`
	P83054                    Number                   `json:"p83054"`
	P83055                    Number                   `json:"p83055"`
	P83067                    Number                   `json:"p83067"`
	P83070                    Number                   `json:"p83070"`
	P83076                    Number                   `json:"p83076"`
	P83077                    Number                   `json:"p83077"`
	P83081                    Number                   `json:"p83081"`
	P83089                    Number                   `json:"p83089"`
	P83095                    Number                   `json:"p83095"`
	P83118                    Number                   `json:"p83118"`
	P83120                    Number                   `json:"p83120"`
	P83127                    Number                   `json:"p83127"`
	Co2Reduce                 UnitValue                `json:"co2_reduce"`
	Co2ReduceTotal            UnitValue                `json:"co2_reduce_total"`
	CurrPower                 UnitValue                `json:"curr_power"`
	DailyIrradiation          UnitValue                `json:"daily_irradiation"`
	DailyIrradiationVirgin    Number                   `json:"daily_irradiation_virgin"`
	PvPower                   UnitValue                `json:"pv_power"`
	PvEnergy                  UnitValue                `json:"pv_energy"`
	EsPower                   UnitValue                `json:"es_power"`
	EsDischargeEnergy         UnitValue                `json:"es_disenergy"`
	EsTotalDischargeEnergy    UnitValue                `json:"es_total_disenergy"`
	UseEnergy                 UnitValue                `json:"use_energy"`
	EsEnergy                  UnitValue                `json:"es_energy"`
	EsTotalEnergy             UnitValue                `json:"es_total_energy"`
	ParamCo2                  Number                   `json:"param_co2"`
	ParamCoal                 Number                   `json:"param_coal"`
	ParamIncome               Number                   `json:"param_income"`
	ParamMeter                Number                   `json:"param_meter"`
	ParamNox                  Number                   `json:"param_nox"`
	ParamPowder               Number                   `json:"param_powder"`
	ParamSo2                  Number                   `json:"param_so2"`
	ParamTree                 Number                   `json:"param_tree"`
	ParamWater                Number                   `json:"param_water"`
	PrScale                   string                   `json:"pr_scale"`
	Radiation                 UnitValue                `json:"radiation"`
	RadiationVirgin           Number                   `json:"radiation_virgin"`
	TodayEnergy               UnitValue                `json:"today_energy"`
	TodayIncome               UnitValue                `json:"today_income"`
	TotalCapacity             UnitValue                `json:"total_capcity"`
	TotalEnergy               UnitValue                `json:"total_energy"`
	TotalIncome               UnitValue                `json:"total_income"`
	TotalInitCo2Accelerate    Number                   `json:"total_init_co2_accelerate"`
	TotalInitElec             Number                   `json:"total_init_elec"`
	TotalInitProfit           Number                   `json:"total_init_profit"`
}

type CommonPowerStationImage struct {
	FileId      Number          `json:"file_id"`
	Id          Number          `json:"id"`
	PicLanguage Number          `json:"pic_language"`
	PicType     Number          `json:"pic_type"`
	PictureName string          `json:"picture_name"`
	PictureURL  string          `json:"picture_url"`
	PsId        Number          `json:"ps_id"`
	PsUnitUUID  json.RawMessage `json:"ps_unit_uuid"`
}

type CommonPowerStationImages = []CommonPowerStationImage

type CommonPsDirectOrgList = []CommonPsDirectOrgListItem

type CommonPsDirectOrgListItem struct {
	OrgId        Number `json:"org_id"`
	OrgIndexCode string `json:"org_index_code"`
	OrgName      string `json:"org_name"`
}

type CommonPsOrgInfo = []CommonPsOrgInfoItem

type CommonPsOrgInfoItem struct {
	DealerOrgCode   string `json:"dealer_org_code"`
	Installer       string `json:"installer"`
	InstallerEmail  string `json:"installer_email"`
	InstallerPhone  string `json:"installer_phone"`
	OrgId           Number `json:"org_id"`
	OrgIndexCode    string `json:"org_index_code"`
	OrgName         string `json:"org_name"`
	PsDealerOrgCode string `json:"ps_dealer_org_code"`
	UpOrgId         Number `json:"up_org_id"`
}

type CommonReportInfo = []CommonReportInfoItem

type CommonReportInfoItem struct {
	PsId                   Number `json:"ps_id"`
	PsName                 string `json:"ps_name"`
	PsStatus               Bool   `json:"ps_status"`
	PsType                 Number `json:"ps_type"`
	PsTypeName             string `json:"ps_type_name"`
	SysScheme              Number `json:"sys_scheme"`
	SysSchemeName          string `json:"sys_scheme_name"`
	DesignCapacity         Number `json:"design_capacity"`
	InstallerPsFaultStatus Number `json:"installer_ps_fault_status"`
	OwnerPsFaultStatus     Number `json:"owner_ps_fault_status"`
	PsFaultStatus          Number `json:"ps_fault_status"`
	ValidFlag              Bool   `json:"valid_flag"`
}

type CommonSelectedOrgList = []CommonSelectedOrgListItem

type CommonSelectedOrgListItem struct {
	OrgId        Number `json:"org_id"`
	OrgIndexCode string `json:"org_index_code"`
	OrgName      string `json:"org_name"`
}

type CommonSnDetailList = []CommonSnDetailListItem

type CommonSnDetailListItem struct {
	CommunicateDeviceType     Number `json:"communicate_device_type"`
	CommunicateDeviceTypeName string `json:"communicate_device_type_name"`
	Id                        Number `json:"id"`
	IsEnable                  Bool   `json:"is_enable"`
	Sn                        string `json:"sn"`
}

type MttvScreenServiceEnergyEquivalentHoursRankingOutput struct {
	Result []json.RawMessage `json:"result"`
}

type MttvScreenServiceEnergyPowerGenerationTrendsOutput struct {
	KpiList []json.RawMessage `json:"kpiList"`
}

type MttvScreenServiceGetPsDeviceListValueInput struct {
	PsId Number `json:"ps_id"`
}

type MttvScreenServiceGetPsDeviceListValueOutput struct {
	List []MttvScreenServiceGetPsDeviceListValueOutputListItem `json:"list"`
}

type MttvScreenServiceGetPsDeviceListValueOutputListItem struct {
	PsKey                   string          `json:"pskey"`
	PsId                    Number          `json:"ps_id"`
	DeviceType              Number          `json:"device_type"`
	DeviceCode              Number          `json:"device_code"`
	ChannelId               Number          `json:"chnnl_id"`
	AttrId                  Number          `json:"attr_id"`
	ComponentAmount         Number          `json:"component_amount"`
	DevFaultStatus          Number          `json:"dev_fault_status"`
	DevStatus               Number          `json:"dev_status"`
	DeviceId                Number          `json:"device_id"`
	DeviceName              string          `json:"device_name"`
	DeviceStatus            string          `json:"device_status"`
	Id                      Number          `json:"id"`
	InstallerDevFaultStatus Number          `json:"installer_dev_fault_status"`
	OrderId                 Number          `json:"orderid"`
	OwnerDevFaultStatus     Number          `json:"owner_dev_fault_status"`
	Posx                    json.RawMessage `json:"posx"`
	Posy                    json.RawMessage `json:"posy"`
	StringAmount            Number          `json:"string_amount"`
	UpUUID                  Number          `json:"up_uuid"`
	UUID                    Number          `json:"uuid"`
	UUIDIndexCode           string          `json:"uuid_index_code"`
}

type MttvScreenServiceGetPsKpiForHoursByPsIdHour struct {
	CurrPower         Number `json:"curr_power"`
	CurrPowerUnit     string `json:"curr_power_unit"`
	CurrRadiation     Number `json:"curr_radiation"`
	CurrRadiationUnit string `json:"curr_radiation_unit"`
	TodayEnergy       Number `json:"today_energy"`
	TodayEnergyUnit   string `json:"today_energy_unit"`
}

type MttvScreenServiceGetPsKpiForHoursByPsIdInput struct {
	PsId Number `json:"ps_id"`
	Day  string `json:"day"`
}

type MttvScreenServiceGetPsKpiForHoursByPsIdOutput struct {
	Hours map[string]MttvScreenServiceGetPsKpiForHoursByPsIdHour `json:"hours"`
}

type MttvScreenServiceGetTheoryAndActualPowerInput struct {
	PsId   Number `json:"ps_id"`
	UserId string `json:"user_id"`
}

type MttvScreenServiceOrgPowerReportInput struct {
	Type Number `json:"type"`
}

type MttvScreenServiceOrgPowerReportOutput struct {
	RespMsg string `json:"respMsg"`
}

type WebAppServiceGetDevicePointAttrsInput struct {
	Uuid        Number `json:"uuid,omitempty"`
	DeviceType2 Number `json:"deviceType"`
	PsId2       Number `json:"psId"`
}

type WebAppServiceGetDevicePointAttrsOutput = []WebAppServiceGetDevicePointAttrsPoint

type WebAppServiceGetDevicePointAttrsPoint struct {
	PsId             Number `json:"psid"`
	DeviceType       Number `json:"pid"`
	ChannelId        Number `json:"chnnlid"`
	Unit             string `json:"unit"`
	OrderId          Number `json:"orderid"`
	PointGroupId     Number `json:"point_group_id"`
	Relate           Number `json:"relate"`
	CodeId           Number `json:"code_id"`
	StationName      string `json:"stationname"`
	StationShortName string `json:"stationshortname"`
	IsParent         Bool   `json:"isparent"`
	DeviceModelId    Number `json:"device_model_id"`
	DeviceName       string `json:"devicename"`
	AType            Number `json:"atype"`
	CType            Number `json:"ctype"`
	Id               string `json:"id"`
	NodeKey          string `json:"nodekey"`
	Name             string `json:"name"`
	TargetUnit       string `json:"target_unit"`
	UnitType         Number `json:"unit_type"`
	Level            Number `json:"level"`
	PointGroupName   string `json:"point_group_name"`
	UnitTypeName     string `json:"unit_type_name"`
}

type WebAppServiceGetDeviceUuidInput struct {
	PsKey string `json:"ps_key"`
}

type WebAppServiceGetDeviceUuidOutput = string

type WebAppServiceGetInverterInfoInput struct {
	PsId Number `json:"ps_id"`
}

type WebAppServiceGetLoadCurveListInput struct {
	PsId       Number `json:"ps_id"`
	MonthDate2 Number `json:"monthDate"`
}

type WebAppServiceGetLoadCurveListOutput struct {
	DayList []json.RawMessage `json:"dayList"`
	PsKey   string            `json:"psKey"`
}

type WebAppServiceGetMqttConfigInfoByAppkeyInput struct {
	AppKey string `json:"app_key"`
}

type WebAppServiceGetMqttConfigInfoByAppkeyOutput struct {
	Code             string   `json:"code"`
	MqttPassword     string   `json:"mqtt_password"`
	MqttRsaPublicKey string   `json:"mqtt_rsa_public_key"`
	MqttType         string   `json:"mqtt_type"`
	MqttURLList      []string `json:"mqtt_url_list"`
	MqttURLListLan   []string `json:"mqtt_url_list_lan"`
	MqttUsername     string   `json:"mqtt_username"`
}

type WebAppServiceGetMultiPowersInput struct {
	PsId Number `json:"ps_id"`
}

type WebAppServiceGetPowerTrendDayDataInput struct {
	BeginTime2 string `json:"beginTime"`
	EndTime2   string `json:"endTime"`
}

type WebAppServiceGetPsCBoxDetailInput struct {
	PsId   Number `json:"ps_id"`
	UpUUID Number `json:"up_uuid"`
}

type WebAppServiceGetPsIdStateInput struct {
	PsId Number `json:"ps_id"`
}

type WebAppServiceGetPsIdStateOutput struct {
	AllPsCount     Number `json:"allPsCount"`
	OffLinePsCount Number `json:"offLinePsCount"`
	OnLinePsCount  Number `json:"onLinePsCount"`
}

type WebAppServiceGetPsListOutput = []WebAppServiceGetPsListOutputItem

type WebAppServiceGetPsListOutputItem struct {
	PsId               Number `json:"psid"`
	PsName             string `json:"psname"`
	ArrearsStatus      Number `json:"arrears_status"`
	DesignCapacity     Number `json:"design_capacity"`
	DesignCapacityUnit string `json:"design_capacity_unit"`
	InstallDate        string `json:"install_date"`
	PsCode             string `json:"ps_code"`
	PsCountryId        Number `json:"ps_country_id"`
	PsLocation         string `json:"ps_location"`
	PsOrgName          string `json:"ps_org_name"`
	PsType             Number `json:"ps_type"`
	ShareType          string `json:"share_type"`
	RowCount           Number `json:"rowCount"`
}

type WebAppServiceGetPsTreeInput struct {
	PsId3 Number `json:"psid"`
}

type WebAppServiceGetPsTreeOutput = []WebAppServiceGetPsTreeOutputItem

type WebAppServiceGetPsTreeOutputItem struct {
	PsId      Number          `json:"psid"`
	Id        Number          `json:"id"`
	ChannelId Number          `json:"chnnlid"`
	Pid       Number          `json:"pid"`
	Name      string          `json:"name"`
	IsParent  Bool            `json:"isparent"`
	Level     Number          `json:"level"`
	Unit      string          `json:"unit"`
	AType     json.RawMessage `json:"atype"`
	CType     json.RawMessage `json:"ctype"`
	NodeKey   Number          `json:"nodekey"`
}

type WebAppServiceGetPsValueInput struct {
	Size    Number `json:"size"`
	CurPage Number `json:"curPage"`
}

type WebAppServiceGetPsValueOutput = []WebAppServiceGetPsValueOutputItem

type WebAppServiceGetPsValueOutputItem struct {
	PsId                   Number                                          `json:"ps_id"`
	Id                     Number                                          `json:"id"`
	Name                   string                                          `json:"name"`
	PsName                 string                                          `json:"ps_name"`
	PsStatus               Number                                          `json:"ps_status"`
	PsType                 Number                                          `json:"ps_type"`
	State                  Bool                                            `json:"state"`
	UpdateTime             string                                          `json:"update_time"`
	PsFaultStatus          Number                                          `json:"ps_fault_status"`
	ArrearsStatus          Number                                          `json:"arrears_status"`
	DesignCapacity         WebAppServiceGetPsValueOutputItemDesignCapacity `json:"design_capacity"`
	DesignCapacityOriginal Number                                          `json:"design_capacity_original"`
	DeviceStatusUpdateTime string                                          `json:"device_status_update_time"`
	EquivalentHour         Number                                          `json:"equivalent_hour"`
	GcjLatitude            Number                                          `json:"gcj_latitude"`
	GcjLongitude           Number                                          `json:"gcj_longitude"`
	InstallerPsFaultStatus Number                                          `json:"installer_ps_fault_status"`
	InverterLoadSum        json.RawMessage                                 `json:"inverter_load_sum"`
	Load                   Number                                          `json:"load"`
	MaxPr                  Number                                          `json:"max_pr"`
	MinPr                  Number                                          `json:"min_pr"`
	OrderNum               Number                                          `json:"order_num"`
	OwnerPsFaultStatus     Number                                          `json:"owner_ps_fault_status"`
	PowerType              Number                                          `json:"power_type"`
	PrramPr                Number                                          `json:"prram_pr"`
	PrramPrValue           Number                                          `json:"prram_pr_value"`
	PsCountryID            Number                                          `json:"ps_country_id"`
	RadiationMax           Number                                          `json:"radiation_max"`
	Res                    Number                                          `json:"res"`
	ShareType              string                                          `json:"share_type"`
	Wgs84Latitude          Number                                          `json:"wgs84_latitude"`
	Wgs84Longitude         Number                                          `json:"wgs84_longitude"`
	RowCount               Number                                          `json:"rowCount"`
	P83012                 Number                                          `json:"p83012"`
	P83013                 Number                                          `json:"p83013"`
	P83020                 Number                                          `json:"p83020"`
	P83022                 Number                                          `json:"p83022"`
	P83022y                Number                                          `json:"p83022y"`
	P83023                 Number                                          `json:"p83023"`
	P83024                 Number                                          `json:"p83024"`
	P83025                 Number                                          `json:"p83025"`
	P83033                 Number                                          `json:"p83033"`
	P83046                 Number                                          `json:"p83046"`
	P83048                 Number                                          `json:"p83048"`
	P83049                 Number                                          `json:"p83049"`
	P83050                 Number                                          `json:"p83050"`
	P83051                 Number                                          `json:"p83051"`
	P83067                 Number                                          `json:"p83067"`
	P83068                 Number                                          `json:"p83068"`
	P83069                 Number                                          `json:"p83069"`
	P83070                 Number                                          `json:"p83070"`
	P83202                 Number                                          `json:"p83202"`
}

type WebAppServiceGetPsValueOutputItemDesignCapacity struct {
	Unit  string `json:"unit"`
	Value Number `json:"value"`
}

type WebAppServiceGetReportInfoByReportIdInput struct {
	ReportId string `json:"report_id"`
}

type WebAppServiceGetReportInfoByReportIdOutput = []WebAppServiceGetReportInfoByReportIdOutputItem

type WebAppServiceGetReportInfoByReportIdOutputItem struct {
	CreateUserID         Number          `json:"create_user_id"`
	ID                   Number          `json:"id"`
	ReportID             Number          `json:"report_id"`
	ReportName           string          `json:"report_name"`
	ReportPsType         Number          `json:"report_ps_type"`
	ReportTemplatePeriod Number          `json:"report_template_period"`
	ReportTemplateType   Number          `json:"report_template_type"`
	PsIDList             json.RawMessage `json:"ps_id_list"`
	SamplingPeriod       json.RawMessage `json:"sampling_period"`
	TimeDimension        Number          `json:"time_dimension"`
	UserIds              Number          `json:"user_ids"`
	PointColumn          string          `json:"point_column"`
	PointName            string          `json:"point_name"`
	Ratio                string          `json:"ratio"`
	ReportTemplatePoint  string          `json:"report_template_point"`
}

type WebAppServiceGetReportListByTypeOutput = []WebAppServiceGetReportListByTypeOutputItem

type WebAppServiceGetReportListByTypeOutputItem struct {
	CreateTime string `json:"create_time"`
	Cycle      Number `json:"cycle"`
	ID         Number `json:"id"`
	MonthDate  string `json:"month_date"`
	PsID       Number `json:"ps_id"`
	ReportName string `json:"report_name"`
	ReportType Number `json:"report_type"`
	Status     Bool   `json:"status"`
	UpdateTime string `json:"update_time"`
}

type WebAppServiceGetReportPsTreeInput struct {
	DeviceType Number `json:"device_type"`
	PsId       Number `json:"ps_id"`
}

type WebAppServiceGetReportPsTreeOutput = []WebAppServiceGetReportPsTreeOutputItem

type WebAppServiceGetReportPsTreeOutputItem struct {
	PsId          Number `json:"ps_id"`
	PsKey         string `json:"ps_key"`
	DeviceType    Number `json:"device_type"`
	PsName        string `json:"ps_name"`
	Id            Number `json:"id"`
	Pid           Number `json:"pid"`
	Name          string `json:"name"`
	DeviceName    string `json:"device_name"`
	IsParent      Bool   `json:"isparent"`
	UUIDIndexCode string `json:"uuid_index_code"`
	RowCount      Number `json:"rowCount"`
}

type WebAppServiceGetSelfReportPointOutput = []WebAppServiceGetSelfReportPointOutputItem

type WebAppServiceGetSelfReportPointOutputItem struct {
	PointId    PointID `json:"point_id"`
	PointName  string  `json:"point_name"`
	Id         Number  `json:"id"`
	DeviceType Number  `json:"device_type"`
	Period     Number  `json:"period"`
}

type WebAppServiceQueryBatteryBoardsListInput struct {
	PsId       Number `json:"ps_id"`
	DeviceType Number `json:"device_type"`
	DeviceSn   string `json:"device_sn,omitempty"`
	Uuid       Number `json:"uuid,omitempty"`
}

type WebAppServiceQueryFaultCodesInput struct {
	FaultName string `json:"fault_name"`
}

type WebAppServiceQueryNounListInput struct {
	FaultTypeCode Number `json:"fault_type_code"`
}

type WebAppServiceQueryNounListOutput struct {
	NounInfo []json.RawMessage `json:"nounInfo"`
}

type WebAppServiceQueryUserCurveTemplateDataDeviceData struct {
	DeviceName string                                        `json:"device_name"`
	DeviceType Number                                        `json:"device_type"`
	DeviceUUID Number                                        `json:"device_uuid"`
	Points     WebAppServiceQueryUserCurveTemplateDataPoints `json:"points"`
}

type WebAppServiceQueryUserCurveTemplateDataInput struct {
	TemplateId string `json:"template_id"`
}

type WebAppServiceQueryUserCurveTemplateDataOutput struct {
	CreateTime   string                                            `json:"create_time"`
	OpenTime     string                                            `json:"open_time"`
	UpdateTime   string                                            `json:"update_time"`
	StartTime    string                                            `json:"start_time"`
	EndTime      string                                            `json:"end_time"`
	DateType     Number                                            `json:"date_type"`
	Cycle        Number                                            `json:"cycle"`
	TemplateId   Number                                            `json:"template_id"`
	TemplateName string                                            `json:"template_name"`
	PointsData   WebAppServiceQueryUserCurveTemplateDataPointsData `json:"points_data"`
}

type WebAppServiceQueryUserCurveTemplateDataPoint struct {
	PointId    PointID                                                    `json:"point_id"`
	PointName  string                                                     `json:"point_name"`
	PsId       Number                                                     `json:"ps_id"`
	PsKey      string                                                     `json:"ps_key"`
	Color      string                                                     `json:"color"`
	DetailId   string                                                     `json:"detail_id"`
	PsName     string                                                     `json:"ps_name"`
	Statistics string                                                     `json:"statistics"`
	Style      string                                                     `json:"style"`
	Unit       string                                                     `json:"unit"`
	DataList   []WebAppServiceQueryUserCurveTemplateDataPointDataListItem `json:"data_list"`
}

type WebAppServiceQueryUserCurveTemplateDataPointDataListItem struct {
	TimeStamp string `json:"time_stamp"`
	Value     string `json:"value"`
}

type WebAppServiceQueryUserCurveTemplateDataPoints = map[string]WebAppServiceQueryUserCurveTemplateDataPoint

type WebAppServiceQueryUserCurveTemplateDataPointsData struct {
	Devices map[string]WebAppServiceQueryUserCurveTemplateDataDeviceData `json:"devices"`
	Order   string                                                       `json:"order"`
}

type WebAppServiceShowPSViewInput struct {
	PsId Number `json:"ps_id"`
}

type WebAppServiceShowPSViewOutput struct {
	BatteryPlateCom       string    `json:"batteryPlateCom"`
	EnvironmentCom        string    `json:"environmentCom"`
	IsPlatformDefaultUnit Bool      `json:"is_platform_default_unit"`
	Normalization         string    `json:"normalization"`
	Todayvalue            string    `json:"todayvalue"`
	Todayweather          Number    `json:"todayweather"`
	TotalAllPower         UnitValue `json:"totalAllPower"`
	Yestedayvalue         string    `json:"yestedayvalue"`
	Yestedayweather       Number    `json:"yestedayweather"`
}

type WebAppServiceShowTjReportInput struct {
	PsId      Number `json:"ps_id"`
	MonthDate string `json:"month_date"`
}

type WebIscmAppServiceCheckDeviceModelOutput struct {
	Id                Number `json:"id"`
	ComType           string `json:"com_type"`
	DeviceFactoryId   string `json:"device_factory_id"`
	DeviceModel       string `json:"device_model"`
	DeviceModelCode   string `json:"device_model_code"`
	DeviceSupplier    string `json:"device_supplier"`
	DeviceType        Number `json:"device_type"`
	DeviceTypeName    string `json:"device_typename"`
	InverterModelType Number `json:"inverter_model_type"`
	IsDataValid       Bool   `json:"isvalid"`
	Phone             string `json:"phone"`
	Protocol          string `json:"protocol"`
	Remark            string `json:"remark"`
	SysId             string `json:"sys_id"`
	SysType           string `json:"sys_type"`
	UpdateDate        string `json:"updatedate"`
	UpdateUserCode    Bool   `json:"updateusercode"`
}

type WebIscmAppServiceContactMessageOperaOutput = string

type WebIscmAppServiceFindImageInputStreamStringOutput = string

type WebIscmAppServiceGetAllDevTypeListOutput = []WebIscmAppServiceGetAllDevTypeListOutputItem

type WebIscmAppServiceGetAllDevTypeListOutputItem struct {
	DevTypeCode Number `json:"devtypecode"`
	DevTypeName string `json:"devtypename"`
}

type WebIscmAppServiceGetAuthKeyListInput struct {
	PsId Number `json:"ps_id"`
}

type WebIscmAppServiceGetAuthKeyOutput = string

type WebIscmAppServiceGetCodeByTypeOutput struct {
	Capital     []WebIscmAppServiceGetCodeByTypeOutputCapitalItem     `json:"capital"`
	Scheduling  []WebIscmAppServiceGetCodeByTypeOutputSchedulingItem  `json:"scheduling"`
	Schema      []WebIscmAppServiceGetCodeByTypeOutputSchemaItem      `json:"schema"`
	StationType []WebIscmAppServiceGetCodeByTypeOutputStationTypeItem `json:"stationtype"`
	Zone        []WebIscmAppServiceGetCodeByTypeOutputZoneItem        `json:"zone"`
}

type WebIscmAppServiceGetCodeByTypeOutputCapitalItem struct {
	CodeValue  string          `json:"code_value"`
	CodeName   string          `json:"code_name"`
	CodeValue2 json.RawMessage `json:"code_value2"`
}

type WebIscmAppServiceGetCodeByTypeOutputSchedulingItem struct {
	CodeValue  string          `json:"code_value"`
	CodeName   string          `json:"code_name"`
	CodeValue2 json.RawMessage `json:"code_value2"`
}

type WebIscmAppServiceGetCodeByTypeOutputSchemaItem struct {
	CodeValue  string          `json:"code_value"`
	CodeName   string          `json:"code_name"`
	CodeValue2 json.RawMessage `json:"code_value2"`
}

type WebIscmAppServiceGetCodeByTypeOutputStationTypeItem struct {
	CodeValue  string          `json:"code_value"`
	CodeName   string          `json:"code_name"`
	CodeValue2 json.RawMessage `json:"code_value2"`
}

type WebIscmAppServiceGetCodeByTypeOutputZoneItem struct {
	CodeValue  string          `json:"code_value"`
	CodeName   string          `json:"code_name"`
	CodeValue2 json.RawMessage `json:"code_value2"`
}

type WebIscmAppServiceGetContactMessageInput struct {
	PsId2 Number `json:"psId"`
}

type WebIscmAppServiceGetContactMessageOutput = string

type WebIscmAppServiceGetDefinitionIdByKeyOutput = string

type WebIscmAppServiceGetDeploymentListOutput = []WebIscmAppServiceGetDeploymentListOutputItem

type WebIscmAppServiceGetDeploymentListOutputItem struct {
	DeploymentTime string `json:"deploymentTime"`
	Id             string `json:"id"`
	Name           string `json:"name"`
}

type WebIscmAppServiceGetDeviceFactoryListByIdsOutput struct {
	DeviceFactoryList []WebIscmAppServiceGetDeviceFactoryListByIdsOutputDeviceFactoryListItem `json:"deviceFactoryList"`
}

type WebIscmAppServiceGetDeviceFactoryListByIdsOutputDeviceFactoryListItem struct {
	Id           Number `json:"id"`
	CustomerCode string `json:"customer_code"`
	CustomerName string `json:"customer_name"`
}

type WebIscmAppServiceGetDeviceModelOutput struct {
	DeviceFactoryList []WebIscmAppServiceGetDeviceModelOutputDeviceFactoryListItem `json:"deviceFactoryList"`
	PowerDeviceModel  WebIscmAppServiceGetDeviceModelOutputPowerDeviceModel        `json:"powerDeviceModel"`
	SysTypeList       []WebIscmAppServiceGetDeviceModelOutputSysTypeListItem       `json:"sysTypeList"`
	AllFactoryList    []WebIscmAppServiceGetDeviceModelOutputAllFactoryListItem    `json:"all_factory_list"`
	DeviceTypeList    []WebIscmAppServiceGetDeviceModelOutputDeviceTypeListItem    `json:"deviceTypeList"`
}

type WebIscmAppServiceGetDeviceModelOutputAllFactoryListItem struct {
	Id             Number `json:"id"`
	FactoryName    string `json:"factory_name"`
	FactoryAddress string `json:"factory_address"`
	FactoryDesc    string `json:"factory_desc"`
	FactoryLogo    string `json:"factory_logo"`
	LinkMan        string `json:"link_man"`
	Remark         string `json:"remark"`
}

type WebIscmAppServiceGetDeviceModelOutputDeviceFactoryListItem struct {
	Id              Number          `json:"id"`
	CustomerCode    string          `json:"customer_code"`
	CustomerName    string          `json:"customer_name"`
	FactoryAddress  string          `json:"factory_address"`
	FactoryDesc     string          `json:"factory_desc"`
	FactoryLogo     string          `json:"factory_logo"`
	FactoryName     string          `json:"factory_name"`
	FactoryNameEnUs string          `json:"factory_name_en_us"`
	FileName        string          `json:"file_name"`
	Industry        json.RawMessage `json:"industry"`
	IndustryName    json.RawMessage `json:"industry_name"`
	LinkMan         string          `json:"link_man"`
	LinkMethod      string          `json:"link_method"`
	OweMonitor      json.RawMessage `json:"owe_monitor"`
	OweRemind       json.RawMessage `json:"owe_remind"`
	Remark          string          `json:"remark"`
}

type WebIscmAppServiceGetDeviceModelOutputDeviceTypeListItem struct {
	TypeId          Number `json:"type_id"`
	TypeCode        Number `json:"type_code"`
	TypeName        string `json:"type_name"`
	TypeNameEn      string `json:"type_name_en"`
	SysId           string `json:"sys_id"`
	SysName         string `json:"sys_name"`
	IsRemoteUpgrade Bool   `json:"is_remote_upgrade"`
	UpdateDate      string `json:"update_date"`
	ValidFlag       Bool   `json:"valid_flag"`
}

type WebIscmAppServiceGetDeviceModelOutputPowerDeviceModel struct {
	Id                        Number `json:"id"`
	SysId                     string `json:"sys_id"`
	SysType                   string `json:"sys_type"`
	ComType                   string `json:"com_type"`
	DeviceFactoryId           string `json:"device_factory_id"`
	DeviceFactoryName         string `json:"device_factory_name"`
	DeviceModel               string `json:"device_model"`
	DeviceModelCode           string `json:"device_model_code"`
	DeviceSupplier            string `json:"device_supplier"`
	DeviceType                Number `json:"device_type"`
	DeviceTypeName            string `json:"device_typename"`
	DeviceVersion             string `json:"device_version"`
	Edition                   Number `json:"edition"`
	InverterModelType         Number `json:"inverter_model_type"`
	IsCountryCheck            Bool   `json:"is_country_check"`
	IsDefaultModel            Bool   `json:"is_default_model"`
	IsHaveBatteryWarranty     Bool   `json:"is_have_battery_warranty"`
	IsReadSet                 Bool   `json:"is_read_set"`
	IsRemoteUpgrade           Bool   `json:"is_remote_upgrade"`
	IsReset                   Bool   `json:"is_reset"`
	IsSupportParamSet         Bool   `json:"is_support_paramset"`
	IsThirdParty              Bool   `json:"is_third_party"`
	IsValid                   Bool   `json:"isvalid"`
	ModelIsSupportFaultRecord Bool   `json:"model_is_support_fault_record"`
	Phone                     string `json:"phone"`
	Protocol                  string `json:"protocol"`
	Remark                    string `json:"remark"`
	UpdateDate                string `json:"updatedate"`
	UpdateUserCode            Bool   `json:"updateusercode"`
}

type WebIscmAppServiceGetDeviceModelOutputSysTypeListItem struct {
	CodeValue  string          `json:"code_value"`
	CodeName   string          `json:"code_name"`
	CodeValue2 json.RawMessage `json:"code_value2"`
}

type WebIscmAppServiceGetDeviceTechnicalOutput struct {
	DeviceTypeList          []WebIscmAppServiceGetDeviceTechnicalOutputDeviceTypeListItem    `json:"deviceTypeList"`
	PowerDeviceTechnicalMap WebIscmAppServiceGetDeviceTechnicalOutputPowerDeviceTechnicalMap `json:"powerDeviceTechnicalMap"`
}

type WebIscmAppServiceGetDeviceTechnicalOutputDeviceTypeListItem struct {
	TypeId   Number `json:"type_id"`
	TypeName string `json:"type_name"`
}

type WebIscmAppServiceGetDeviceTechnicalOutputPowerDeviceTechnicalMap struct {
	ComType            string          `json:"com_type"`
	DeviceModel        string          `json:"device_model"`
	DeviceModelCode    string          `json:"device_model_code"`
	ModelId            Number          `json:"model_id"`
	TechCode           string          `json:"tech_code"`
	TechContent        string          `json:"tech_content"`
	TechContentTransId Number          `json:"tech_content_trans_id"`
	TechCreateTime     string          `json:"tech_createtime"`
	TechCreator        string          `json:"tech_creator"`
	TechDescription    json.RawMessage `json:"tech_description"`
	TechId             Number          `json:"tech_id"`
	TechModifier       json.RawMessage `json:"tech_modifier"`
	TechModifyTime     string          `json:"tech_modifytime"`
	TechName           string          `json:"tech_name"`
	TypeId             Number          `json:"type_id"`
	TypeName           string          `json:"type_name"`
}

type WebIscmAppServiceGetDeviceTypeInfoByIdInput struct {
	CodeType string `json:"code_type"`
}

type WebIscmAppServiceGetDeviceTypeInfoByIdOutput struct {
	PowerDeviceTypeMap WebIscmAppServiceGetDeviceTypeInfoByIdOutputPowerDeviceTypeMap `json:"powerDeviceTypeMap"`
	SysList            []WebIscmAppServiceGetDeviceTypeInfoByIdOutputSysListItem      `json:"sysList"`
}

type WebIscmAppServiceGetDeviceTypeInfoByIdOutputPowerDeviceTypeMap struct {
	UpdateDate      string `json:"update_date"`
	SysId           string `json:"sys_id"`
	SysName         string `json:"sys_name"`
	TypeCode        Number `json:"type_code"`
	TypeId          Number `json:"type_id"`
	TypeName        string `json:"type_name"`
	TypeNameEn      string `json:"type_name_en"`
	IsRemoteUpgrade Bool   `json:"is_remote_upgrade"`
	ValidFlag       Bool   `json:"valid_flag"`
}

type WebIscmAppServiceGetDeviceTypeInfoByIdOutputSysListItem struct {
	CodeValue  string          `json:"code_value"`
	CodeName   string          `json:"code_name"`
	CodeValue2 json.RawMessage `json:"code_value2"`
}

type WebIscmAppServiceGetDeviceTypeOutput = []WebIscmAppServiceGetDeviceTypeOutputItem

type WebIscmAppServiceGetDeviceTypeOutputItem struct {
	TypeCode Number `json:"type_code"`
	TypeName string `json:"type_name"`
}

type WebIscmAppServiceGetMaterialListOutput struct {
	MaterialList []json.RawMessage `json:"materialList"`
}

type WebIscmAppServiceGetMaxDeviceIdByPsIdInput struct {
	PsId Number `json:"ps_id"`
}

type WebIscmAppServiceGetMaxDeviceIdByPsIdOutput struct {
	MaxDeviceId Number `json:"max_device_id"`
}

type WebIscmAppServiceGetModelPointsInput struct {
	DeviceModelId string `json:"device_model_id"`
}

type WebIscmAppServiceGetModelPointsOutput = []WebIscmAppServiceGetModelPointsOutputItem

type WebIscmAppServiceGetModelPointsOutputItem struct {
	DeviceModelId Number `json:"device_model_id"`
	PointId       Number `json:"point_id"`
	CodeId        Number `json:"code_id"`
	OrderNum      Number `json:"order_num"`
}

type WebIscmAppServiceGetMoneyUnitListOutput = []WebIscmAppServiceGetMoneyUnitListOutputItem

type WebIscmAppServiceGetMoneyUnitListOutputItem struct {
	CodeId   string `json:"code_id"`
	CodeName string `json:"code_name"`
}

type WebIscmAppServiceGetNationListOutput = []WebIscmAppServiceGetNationListOutputItem

type WebIscmAppServiceGetNationListOutputItem struct {
	NationCode string `json:"nation_code"`
	Nation     string `json:"nation"`
}

type WebIscmAppServiceGetOrgListOutput = []WebIscmAppServiceGetOrgListOutputItem

type WebIscmAppServiceGetOrgListOutputItem struct {
	OrgId                   Number          `json:"org_id"`
	OrgName                 string          `json:"org_name"`
	OrgType                 string          `json:"org_type"`
	OrgScale                string          `json:"org_scale"`
	AreaCode                json.RawMessage `json:"area_code"`
	BankName                string          `json:"bank_name"`
	BankNum                 string          `json:"bank_num"`
	BankOrgNum              string          `json:"bank_org_num"`
	Business                string          `json:"business"`
	BusinessLicence         string          `json:"business_licence"`
	BusinessScope           string          `json:"business_scope"`
	ChildSize               Number          `json:"childsize"`
	CorporateIdentityNum    string          `json:"corporate_identity_num"`
	CorporateIdentityType   string          `json:"corporate_identity_type"`
	CorporateName           string          `json:"corporate_name"`
	Country                 string          `json:"country"`
	CountryEnUs             string          `json:"country_en_us"`
	Currency                string          `json:"currency"`
	FaxNo                   string          `json:"fax_no"`
	HotLine                 string          `json:"hot_line"`
	Introduction            string          `json:"introduction"`
	Logo                    json.RawMessage `json:"logo"`
	NetProperty             json.RawMessage `json:"net_property"`
	OrganizationCertificate string          `json:"organization_certificate"`
	PostalCode              string          `json:"postalcode"`
	RegisterNum             string          `json:"register_num"`
	RegisteredAddress       string          `json:"registered_address"`
	RegisteredArea          string          `json:"registered_area"`
	RegisteredCapital       Number          `json:"registered_capital"`
	RegisteredDate          string          `json:"registered_date"`
	ServiceEmail            string          `json:"service_emaill"`
	TaxCertificate          string          `json:"tax_certificate"`
	TelNo                   string          `json:"tel_no"`
	TimezoneID              string          `json:"timezone_id"`
	WebSite                 string          `json:"web_site"`
}

type WebIscmAppServiceGetOrgUserMapDataOutput struct {
	CurPage    Number            `json:"curPage"`
	IsMore     json.RawMessage   `json:"isMore"`
	PageList   []json.RawMessage `json:"pageList"`
	RowCount   Number            `json:"rowCount"`
	Size       Number            `json:"size"`
	StartIndex json.RawMessage   `json:"startIndex"`
	TotalPage  json.RawMessage   `json:"totalPage"`
}

type WebIscmAppServiceGetPointInfoOutput struct {
	DeviceTypeList         []WebIscmAppServiceGetPointInfoOutputDeviceTypeListItem         `json:"deviceTypeList"`
	DisplayModeList        []WebIscmAppServiceGetPointInfoOutputDisplayModeListItem        `json:"displayModeList"`
	PointCalTypeList       []WebIscmAppServiceGetPointInfoOutputPointCalTypeListItem       `json:"pointCalTypeList"`
	PointTypeList          []WebIscmAppServiceGetPointInfoOutputPointTypeListItem          `json:"pointTypeList"`
	PolymerizationModeList []WebIscmAppServiceGetPointInfoOutputPolymerizationModeListItem `json:"polymerizationModeList"`
	PowerPointManage       json.RawMessage                                                 `json:"powerPointManage"`
}

type WebIscmAppServiceGetPointInfoOutputDeviceTypeListItem struct {
	DeviceType Number `json:"device_type"`
	DeviceName string `json:"device_name"`
}

type WebIscmAppServiceGetPointInfoOutputDisplayModeListItem struct {
	PointType string `json:"point_type"`
	CodeName  string `json:"code_name"`
}

type WebIscmAppServiceGetPointInfoOutputPointCalTypeListItem struct {
	CodeValue  string          `json:"code_value"`
	CodeName   string          `json:"code_name"`
	CodeValue2 json.RawMessage `json:"code_value2"`
}

type WebIscmAppServiceGetPointInfoOutputPointTypeListItem struct {
	PointType string `json:"point_type"`
	CodeName  string `json:"code_name"`
}

type WebIscmAppServiceGetPointInfoOutputPolymerizationModeListItem struct {
	PointType string `json:"point_type"`
	CodeName  string `json:"code_name"`
}

type WebIscmAppServiceGetPointInfoPageOutput struct {
	DeviceTypeList []WebIscmAppServiceGetPointInfoPageOutputDeviceTypeListItem `json:"deviceTypeList"`
	PointTypeList  []WebIscmAppServiceGetPointInfoPageOutputPointTypeListItem  `json:"pointTypeList"`
}

type WebIscmAppServiceGetPointInfoPageOutputDeviceTypeListItem struct {
	DeviceType Number `json:"device_type"`
	DeviceName string `json:"device_name"`
}

type WebIscmAppServiceGetPointInfoPageOutputPointTypeListItem struct {
	PointType string `json:"point_type"`
	CodeName  string `json:"code_name"`
}

type WebIscmAppServiceGetPowerDeviceChannlInput struct {
	Id Number `json:"id"`
}

type WebIscmAppServiceGetPowerDeviceChannlOutput struct {
	Id                 Number          `json:"id"`
	PsId               Number          `json:"psid"`
	ChannelDescription json.RawMessage `json:"channeldesc"`
	ChannelId          Number          `json:"channelid"`
	ChannelName        string          `json:"channelname"`
	ChannelId2         Number          `json:"chnnl_id"`
	CrtUsername        json.RawMessage `json:"crtusername"`
	DataFlag           Number          `json:"dataflag"`
	FlagServer         json.RawMessage `json:"flagserver"`
	ProtocolType       json.RawMessage `json:"protocoltype"`
	HostIp             json.RawMessage `json:"hostip"`
	TcpMode            json.RawMessage `json:"tcpmode"`
	TcpPort            json.RawMessage `json:"tcpport"`
	IsSure             Bool            `json:"is_sure"`
	IsEnable           Bool            `json:"isenable"`
	PsGuid             string          `json:"psguid"`
	SnCode             string          `json:"sncode"`
}

type WebIscmAppServiceGetPowerDeviceFactoryListCountOutput struct {
	Count Number `json:"count"`
}

type WebIscmAppServiceGetPowerDeviceFactoryOutput struct {
	IndustryList    []WebIscmAppServiceGetPowerDeviceFactoryOutputIndustryListItem    `json:"industryList"`
	PowerDeviceList []WebIscmAppServiceGetPowerDeviceFactoryOutputPowerDeviceListItem `json:"powerDeviceList"`
}

type WebIscmAppServiceGetPowerDeviceFactoryOutputIndustryListItem struct {
	CodeValue  string          `json:"code_value"`
	CodeName   string          `json:"code_name"`
	CodeValue2 json.RawMessage `json:"code_value2"`
}

type WebIscmAppServiceGetPowerDeviceFactoryOutputPowerDeviceListItem struct {
	Id              Number          `json:"id"`
	CustomerCode    string          `json:"customer_code"`
	CustomerName    string          `json:"customer_name"`
	FactoryAddress  string          `json:"factory_address"`
	FactoryDesc     string          `json:"factory_desc"`
	FactoryLogo     string          `json:"factory_logo"`
	FactoryName     string          `json:"factory_name"`
	FactoryNameEnUs string          `json:"factory_name_en_us"`
	FileName        string          `json:"file_name"`
	Industry        Number          `json:"industry"`
	IndustryName    string          `json:"industry_name"`
	LinkMan         string          `json:"link_man"`
	LinkMethod      string          `json:"link_method"`
	OweMonitor      json.RawMessage `json:"owe_monitor"`
	OweRemind       json.RawMessage `json:"owe_remind"`
	Remark          string          `json:"remark"`
}

type WebIscmAppServiceGetPowerDeviceInfoInput struct {
	Uuid       string `json:"uuid"`
	DeviceType Number `json:"device_type"`
}

type WebIscmAppServiceGetPowerDeviceInfoOutput struct {
	DeviceList     []WebIscmAppServiceGetPowerDeviceInfoOutputDeviceListItem     `json:"deviceList"`
	DeviceProValue []WebIscmAppServiceGetPowerDeviceInfoOutputDeviceProValueItem `json:"deviceProValue"`
}

type WebIscmAppServiceGetPowerDeviceInfoOutputDeviceListItem struct {
	PsId             Number          `json:"ps_id"`
	PsName           string          `json:"ps_name"`
	BatVersion       string          `json:"bat_version"`
	BatteryVersion   json.RawMessage `json:"battery_version"`
	ChannelId        Number          `json:"chnnl_id"`
	ClassName        string          `json:"class_name"`
	ComType          string          `json:"com_type"`
	CommandStatus    Number          `json:"command_status"`
	CountryId        Number          `json:"country_id"`
	CpldVersion      json.RawMessage `json:"cpld_version"`
	DeviceCode       Number          `json:"device_code"`
	DeviceFactoryId  json.RawMessage `json:"device_factory_id"`
	DeviceId         Number          `json:"device_id"`
	DeviceModel      string          `json:"device_model"`
	DeviceModelCode  string          `json:"device_model_code"`
	DeviceModelId    Number          `json:"device_model_id"`
	DeviceName       string          `json:"device_name"`
	DeviceProFactory json.RawMessage `json:"device_pro_factry"`
	DeviceProSn      string          `json:"device_pro_sn"`
	DeviceStatus     Number          `json:"device_status"`
	DeviceSubType    json.RawMessage `json:"device_sub_type"`
	DeviceType       Number          `json:"device_type"`
	FactoryName      string          `json:"factory_name"`
	GridTypeId       Number          `json:"grid_type_id"`
	IsDisplay        Bool            `json:"is_display"`
	IsHaveVersion    Bool            `json:"is_haveversion"`
	IsLoad           Bool            `json:"is_load"`
	IsPublic         Bool            `json:"is_public"`
	IsTotalDc        Bool            `json:"is_total_dc"`
	IsUse            Bool            `json:"is_use"`
	IsVirtualUnit    Bool            `json:"is_virtual_unit"`
	LcdVersion       string          `json:"lcd_version"`
	MachineVersion   json.RawMessage `json:"machine_version"`
	McuVersion       json.RawMessage `json:"mcu_version"`
	MdspVersion      string          `json:"mdsp_version"`
	PvdVersion       json.RawMessage `json:"pvd_version"`
	RelState         Number          `json:"rel_state"`
	SdspVersion      string          `json:"sdsp_version"`
	SyncDate         string          `json:"sync_date"`
	TempVersion      json.RawMessage `json:"temp_version"`
	UpdateDate       string          `json:"update_date"`
	UUID             Number          `json:"uuid"`
	Version1         string          `json:"version1"`
	Version2         string          `json:"version2"`
	Version3         string          `json:"version3"`
	Version4         string          `json:"version4"`
	Version5         json.RawMessage `json:"version5"`
	Version6         json.RawMessage `json:"version6"`
	Version7         json.RawMessage `json:"version7"`
	Version8         json.RawMessage `json:"version8"`
	Version9         json.RawMessage `json:"version9"`
	Version10        json.RawMessage `json:"version10"`
	Version11        json.RawMessage `json:"version11"`
	Version12        json.RawMessage `json:"version12"`
}

type WebIscmAppServiceGetPowerDeviceInfoOutputDeviceProValueItem struct {
	ProCode            string `json:"pro_code"`
	ProName            string `json:"pro_name"`
	ProValue           string `json:"pro_value"`
	PropertyOrderId    Number `json:"property_order_id"`
	IsParamSetProperty Bool   `json:"is_param_set_property"`
	CheckRule          string `json:"check_rule"`
}

type WebIscmAppServiceGetPowerDeviceModelListInput struct {
	DeviceType Number `json:"device_type"`
}

type WebIscmAppServiceGetPowerDeviceModelListOutput = []WebIscmAppServiceGetPowerDeviceModelListOutputItem

type WebIscmAppServiceGetPowerDeviceModelListOutputItem struct {
	ModelId           Number `json:"model_id"`
	InverterModelType Number `json:"inverter_model_type"`
	DeviceModelCode   string `json:"device_model_code"`
	ModelName         string `json:"model_name"`
	IsCountryCheck    Bool   `json:"is_country_check"`
	IsReadSet         Bool   `json:"is_read_set"`
	IsReset           Bool   `json:"is_reset"`
	IsThirdParty      Bool   `json:"is_third_party"`
}

type WebIscmAppServiceGetPowerDeviceModelTechListInput struct {
	DeviceType Number `json:"device_type"`
}

type WebIscmAppServiceGetPowerDeviceModelTechListOutput = []WebIscmAppServiceGetPowerDeviceModelTechListOutputItem

type WebIscmAppServiceGetPowerDeviceModelTechListOutputItem struct {
	CodeId          Number          `json:"code_id"`
	CodeValue       string          `json:"code_value"`
	CodeName        string          `json:"code_name"`
	DefaultValue    json.RawMessage `json:"default_value"`
	TechDescription json.RawMessage `json:"tech_description"`
}

type WebIscmAppServiceGetPowerDeviceOutput struct {
	ChannelId        Number          `json:"channelId"`
	ClassCode        Number          `json:"classCode"`
	DeviceCode       Number          `json:"deviceCode"`
	DeviceId         Number          `json:"deviceId"`
	DeviceName       string          `json:"deviceName"`
	DeviceStatus     json.RawMessage `json:"deviceStatus"`
	IsDisplay        Bool            `json:"isDisplay"`
	IsUse            Bool            `json:"isUse"`
	ParentDeviceCode json.RawMessage `json:"parentDeviceCode"`
	ParentGateWay    json.RawMessage `json:"parentGateWay"`
	Producer         json.RawMessage `json:"producer"`
	PsGUID           string          `json:"psGuid"`
	SnCode           json.RawMessage `json:"snCode"`
	SyncDate         json.RawMessage `json:"syncDate"`
	UpdateDate       string          `json:"updateDate"`
	UpdateUserCode   json.RawMessage `json:"updateUserCode"`
}

type WebIscmAppServiceGetPowerDeviceTypeListOutput = []WebIscmAppServiceGetPowerDeviceTypeListOutputItem

type WebIscmAppServiceGetPowerDeviceTypeListOutputItem struct {
	UpdateDate      string `json:"update_date"`
	SysId           string `json:"sys_id"`
	SysName         string `json:"sys_name"`
	TypeId          Number `json:"type_id"`
	TypeCode        Number `json:"type_code"`
	TypeName        string `json:"type_name"`
	TypeNameEn      string `json:"type_name_en"`
	IsRemoteUpgrade Bool   `json:"is_remote_upgrade"`
	ValidFlag       Bool   `json:"valid_flag"`
}

type WebIscmAppServiceGetPowerPlanListOutput = []WebIscmAppServiceGetPowerPlanListOutputItem

type WebIscmAppServiceGetPowerPlanListOutputItem struct {
	PsId          Number `json:"ps_id"`
	January       Number `json:"one"`
	February      Number `json:"two"`
	March         Number `json:"three"`
	April         Number `json:"four"`
	May           Number `json:"five"`
	June          Number `json:"six"`
	July          Number `json:"seven"`
	August        Number `json:"eight"`
	September     Number `json:"nine"`
	October       Number `json:"ten"`
	November      Number `json:"eleven"`
	December      Number `json:"twelve"`
	YearPlanPower Number `json:"year_plan_power"`
}

type WebIscmAppServiceGetPowerStationInfoInput struct {
	PsId2 Number `json:"psId"`
}

type WebIscmAppServiceGetPowerStationInfoOutput struct {
	RemindType json.RawMessage                                            `json:"remindType"`
	PsList     []WebIscmAppServiceGetPowerStationInfoOutputPsListItem     `json:"psList"`
	PsMap      WebIscmAppServiceGetPowerStationInfoOutputPsMap            `json:"psMap"`
	SnInfoList []WebIscmAppServiceGetPowerStationInfoOutputSnInfoListItem `json:"snInfoList"`
}

type WebIscmAppServiceGetPowerStationInfoOutputPsListItem struct {
	PsId                  Number          `json:"ps_id"`
	PsType                Number          `json:"ps_type"`
	BatteryPlateArea      json.RawMessage `json:"battery_plate_area"`
	BatteryType           Number          `json:"battery_type"`
	ConnectGrid           json.RawMessage `json:"connect_grid"`
	ContactMobile         json.RawMessage `json:"contact_mobile"`
	ContactMobileBak      json.RawMessage `json:"contact_mobile_bak"`
	ContactName           string          `json:"contact_name"`
	ContactTel            json.RawMessage `json:"contact_tel"`
	CreateTime            string          `json:"create_time"`
	CreateUserId          Number          `json:"create_user_id"`
	DesignCapacity        Number          `json:"design_capacity"`
	DesignCapacityBattery Number          `json:"design_capacity_battery"`
	EquivalentHour        Number          `json:"equivalent_hour"`
	GetCostCycle          Number          `json:"get_cost_cycle"`
	InverterLoadSum       json.RawMessage `json:"inverter_load_sum"`
	IsNewVersion          Bool            `json:"isNewVersion"`
	IsAgreeGdpr           Bool            `json:"is_agree_gdpr"`
	IsGdpr                Bool            `json:"is_gdpr"`
	IsOpenProtocol        Bool            `json:"is_open_protocol"`
	IsReceiveNotice       Bool            `json:"is_receive_notice"`
	IsSharePosition       Bool            `json:"is_share_position"`
	MobileTel             json.RawMessage `json:"moble_tel"`
	Monetary              json.RawMessage `json:"monetary"`
	ParamCo2              Number          `json:"param_co2"`
	ParamConvertRate      Number          `json:"param_conver_rate"`
	ParamIncome           Number          `json:"param_income"`
	ParamIncomeUnit       Number          `json:"param_income_unit"`
	ParamTemperature      json.RawMessage `json:"param_temperature"`
	ParamTree             Number          `json:"param_tree"`
	PrAddition            Number          `json:"pr_addition"`
	PrMax                 Number          `json:"pr_max"`
	PrMin                 Number          `json:"pr_min"`
	PrRatio               Number          `json:"pr_ratio"`
	PsEmail               string          `json:"ps_email"`
	PwCost                Number          `json:"pw_cost"`
	RadiationMax          Number          `json:"radiation_max"`
	UserAccount           string          `json:"user_account"`
	UserEmail             string          `json:"user_email"`
	UserName              string          `json:"user_name"`
}

type WebIscmAppServiceGetPowerStationInfoOutputPsMap struct {
	PsId              Number          `json:"psid"`
	PsType            Number          `json:"pstype"`
	AccessType        json.RawMessage `json:"access_type"`
	AreaType          json.RawMessage `json:"area_type"`
	AreaId            json.RawMessage `json:"areaid"`
	BuildDate         string          `json:"build_date"`
	BuildStatus       Number          `json:"buildstatus"`
	CapitalType       Number          `json:"capitaltype"`
	City              json.RawMessage `json:"city"`
	Country           json.RawMessage `json:"country"`
	CountyCode        json.RawMessage `json:"county_code"`
	DistrictFlag      Number          `json:"district_flag"`
	DivisionCode      json.RawMessage `json:"division_code"`
	Email             string          `json:"email"`
	ExpectInstallDate string          `json:"expect_install_date"`
	FaultSendType     json.RawMessage `json:"fault_send_type"`
	GcjLatitude       Number          `json:"gcj_latitude"`
	GcjLongitude      Number          `json:"gcj_longitude"`
	GprsLatitude      Number          `json:"gprs_latitude"`
	GprsLongitude     Number          `json:"gprs_longitude"`
	InstallDate       string          `json:"installdate"`
	InvestmentType    Number          `json:"investment_type"`
	Latitude          Number          `json:"latitude"`
	Longitude         Number          `json:"longitude"`
	MapLatitude       Number          `json:"map_latitude"`
	MapLongitude      Number          `json:"map_longitude"`
	MonitorUrl        json.RawMessage `json:"montorurl"`
	Name              json.RawMessage `json:"name"`
	NameCode          json.RawMessage `json:"name_code"`
	Nation            json.RawMessage `json:"nation"`
	NationCode        json.RawMessage `json:"nation_code"`
	Nmi               string          `json:"nmi"`
	OperateYear       json.RawMessage `json:"operate_year"`
	OperationBusName  json.RawMessage `json:"operationbusname"`
	OrgIndexCode      json.RawMessage `json:"org_index_code"`
	OrgIndexCodeName  string          `json:"org_index_code_name"`
	OrganizationId    json.RawMessage `json:"organization_id"`
	OrganizationName  json.RawMessage `json:"organization_name"`
	PanoramaLevel     json.RawMessage `json:"panorama_level"`
	Producer          json.RawMessage `json:"producer"`
	Prov              json.RawMessage `json:"prov"`
	ProvCode          json.RawMessage `json:"prov_code"`
	PsBuildDate       string          `json:"ps_build_date"`
	PsCountryId       Number          `json:"ps_country_id"`
	PsCode            string          `json:"pscode"`
	PsDesc            json.RawMessage `json:"psdesc"`
	PsGuid            string          `json:"psguid"`
	PsHolder          string          `json:"psholder"`
	PsLocation        string          `json:"pslocation"`
	PsName            string          `json:"psname"`
	PsNameEnus        json.RawMessage `json:"psnameenus"`
	PsOrgId           json.RawMessage `json:"psorgid"`
	PsOrgName         json.RawMessage `json:"psorgname"`
	SafeStartDate     string          `json:"safe_start_date"`
	SchedulingType    Number          `json:"schedulingtype"`
	Shortname         string          `json:"shortname"`
	Sn                string          `json:"sn"`
	Street            json.RawMessage `json:"street"`
	SysScheme         Number          `json:"sysscheme"`
	Timezone          Number          `json:"timezone"`
	TownCode          json.RawMessage `json:"town_code"`
	UploadProtocol    Number          `json:"uploadprotocol"`
	UserAccount       string          `json:"user_account"`
	ValidFlag         Bool            `json:"validflag"`
	VideoPath         json.RawMessage `json:"videopath"`
	VillageCode       json.RawMessage `json:"village_code"`
	WgsLatitude       Number          `json:"wgs_latitude"`
	WgsLongitude      Number          `json:"wgs_longitude"`
}

type WebIscmAppServiceGetPowerStationInfoOutputSnInfoListItem struct {
	PsId         Number          `json:"ps_id"`
	Sn           string          `json:"sn"`
	Id           Number          `json:"id"`
	ChannelDesc  json.RawMessage `json:"chnnl_desc"`
	ChannelId    Number          `json:"chnnl_id"`
	ChannelName  string          `json:"chnnl_name"`
	CrtDate      string          `json:"crt_date"`
	CrtUserName  json.RawMessage `json:"crt_user_name"`
	DataFlag     Number          `json:"data_flag"`
	FlagServer   json.RawMessage `json:"flag_server"`
	HostIP       json.RawMessage `json:"host_ip"`
	IsEnable     Bool            `json:"is_enable"`
	ProtocolType json.RawMessage `json:"protocol_type"`
	PsGUID       json.RawMessage `json:"ps_guid"`
	Secret       string          `json:"secrit"`
	TcpMode      json.RawMessage `json:"tcp_mode"`
	TcpPort      json.RawMessage `json:"tcp_port"`
}

type WebIscmAppServiceGetPowerStationListOutput = []WebIscmAppServiceGetPowerStationListOutputItem

type WebIscmAppServiceGetPowerStationListOutputItem struct {
	PsId        Number `json:"ps_id"`
	PsName      string `json:"ps_name"`
	PsShortName string `json:"ps_short_name"`
}

type WebIscmAppServiceGetPsTreeMenuInput struct {
	PsId Number `json:"ps_id"`
}

type WebIscmAppServiceGetPsTreeMenuOutput struct {
	List []WebIscmAppServiceGetPsTreeMenuPs `json:"list"`
}

type WebIscmAppServiceGetPsTreeMenuPs struct {
	PsKey         string `json:"ps_key"`
	PsId          Number `json:"ps_id"`
	PsName        string `json:"ps_name"`
	DevPsId       Number `json:"dev_ps_id"`
	DeviceType    Number `json:"device_type"`
	DeviceName    string `json:"device_name"`
	IsPublic      Bool   `json:"is_public"`
	IsVirtualUnit Bool   `json:"is_virtual_unit"`
	UpUUID        Number `json:"up_uuid"`
	UUID          Number `json:"uuid"`
	UUIDIndexCode string `json:"uuid_index_code"`
}

type WebIscmAppServiceGetSysHomeList2Input struct {
	UserId string `json:"userId"`
}

type WebIscmAppServiceGetSysMenuInput struct {
	MenuId Number `json:"menuId"`
}

type WebIscmAppServiceGetSysMenuOutput struct {
	MenuId           Number          `json:"menuid"`
	MenuLevel        Number          `json:"menulevel"`
	MenuName         string          `json:"menuname"`
	MenuOrder        Number          `json:"menuorder"`
	MenuType         string          `json:"menutype"`
	MenuUrl          string          `json:"menuurl"`
	MenuCode         string          `json:"menucode"`
	MenuDesc         string          `json:"menudesc"`
	MenuValidFlag    Bool            `json:"menuvalidflag"`
	IsThirdPlatform  Bool            `json:"isthirdplatform"`
	OpenType         string          `json:"opentype"`
	UrlTarget        string          `json:"urltarget"`
	FatherMenu       string          `json:"fathermenu"`
	FatherMenuId     Number          `json:"fathermenuid"`
	Belongs          json.RawMessage `json:"belongs"`
	IconFileId       json.RawMessage `json:"iconfileid"`
	IconUrl          json.RawMessage `json:"iconurl"`
	IsOpen           json.RawMessage `json:"isopen"`
	PrivilegeCodeStr json.RawMessage `json:"privilegecodestr"`
	ReportId         json.RawMessage `json:"report_id"`
	VueIcon          json.RawMessage `json:"vueIcon"`
	VuePath          json.RawMessage `json:"vuePath"`
}

type WebIscmAppServiceGetUserMenuLsInput struct {
	UserId string `json:"userId"`
}

type WebIscmAppServiceGetUserMenuLsOutput = []WebIscmAppServiceGetUserMenuLsOutputItem

type WebIscmAppServiceGetUserMenuLsOutputItem struct {
	MenuId        Number `json:"menuid"`
	MenuLevel     Number `json:"menulevel"`
	MenuName      string `json:"menuname"`
	MenuOrder     Number `json:"menuorder"`
	MenuCode      string `json:"menucode"`
	MenuType      string `json:"menutype"`
	MenuUrl       string `json:"menuurl"`
	OpenType      string `json:"opentype"`
	ParMenuId     Number `json:"parmenuid"`
	PrivilegeCode string `json:"privilegecode"`
	UrlTarget     string `json:"urltarget"`
}

type WebIscmAppServiceGetVillageListOutput = []WebIscmAppServiceGetVillageListOutputItem

type WebIscmAppServiceGetVillageListOutputItem struct {
	VillageCode string `json:"village_code"`
	Village     string `json:"village"`
}

type WebIscmAppServiceModelPointsPageInput struct {
	DeviceModelId string `json:"device_model_id"`
	DeviceType    Number `json:"device_type"`
}

type WebIscmAppServiceModelPointsPageOutput struct {
	PointList []WebIscmAppServiceModelPointsPageOutputPointListItem `json:"pointList"`
	ModelList []WebIscmAppServiceModelPointsPageOutputModelListItem `json:"modelList"`
}

type WebIscmAppServiceModelPointsPageOutputModelListItem struct {
	DeviceModelId   Number `json:"device_model_id"`
	DeviceModel     string `json:"device_model"`
	DeviceModelCode string `json:"device_model_code"`
}

type WebIscmAppServiceModelPointsPageOutputPointListItem struct {
	PointId             Number `json:"point_id"`
	PointName           string `json:"point_name"`
	CodeId              Number `json:"code_id"`
	DeviceModelId       Number `json:"device_model_id"`
	IsShow              Bool   `json:"is_show"`
	IsSupportSecondData Bool   `json:"is_support_second_data"`
	OrderNum            Number `json:"order_num"`
}

type WebIscmAppServiceQueryDeviceListForBackSysDevice struct {
	UUID       Number `json:"uuid"`
	DeviceCode Number `json:"device_code"`
	DeviceType Number `json:"device_type"`
	ChannelId  Number `json:"chnnl_id"`
	DeviceId   Number `json:"device_id"`
	TypeName   string `json:"type_name"`
	DeviceName string `json:"device_name"`
	IsPublic   Bool   `json:"is_public"`
	RelState   Number `json:"rel_state"`
	UpUUID     Number `json:"up_uuid"`
}

type WebIscmAppServiceQueryDeviceListForBackSysInput struct {
	PsId Number `json:"ps_id"`
}

type WebIscmAppServiceQueryDeviceListForBackSysOutput = []WebIscmAppServiceQueryDeviceListForBackSysDevice

type WebIscmAppServiceQueryDutyTypeOutput = []WebIscmAppServiceQueryDutyTypeOutputItem

type WebIscmAppServiceQueryDutyTypeOutputItem struct {
	CodeId     Number          `json:"code_id"`
	CodeName   string          `json:"code_name"`
	CodeType   Number          `json:"code_type"`
	CodeValue  string          `json:"code_value"`
	CodeValue2 json.RawMessage `json:"code_value2"`
}

type WebIscmAppServiceUpdatePointInfoInput struct {
	PointName    string  `json:"point_name"`
	Id           string  `json:"id"`
	DeviceType   Number  `json:"device_type"`
	PointId      PointID `json:"point_id"`
	PointType    string  `json:"point_type"`
	PointGroupId string  `json:"point_group_id"`
}

type WebIscmAppServiceViewDeviceModelOutput struct {
	DeviceFactoryList []WebIscmAppServiceViewDeviceModelOutputDeviceFactoryListItem `json:"deviceFactoryList"`
	DeviceTypeList    []WebIscmAppServiceViewDeviceModelOutputDeviceTypeListItem    `json:"deviceTypeList"`
	SysTypeList       []WebIscmAppServiceViewDeviceModelOutputSysTypeListItem       `json:"sysTypeList"`
}

type WebIscmAppServiceViewDeviceModelOutputDeviceFactoryListItem struct {
	CustomerCode    string          `json:"customer_code"`
	CustomerName    string          `json:"customer_name"`
	FactoryAddress  string          `json:"factory_address"`
	FactoryDesc     string          `json:"factory_desc"`
	FactoryLogo     string          `json:"factory_logo"`
	FactoryName     string          `json:"factory_name"`
	FactoryNameEnUs string          `json:"factory_name_en_us"`
	FileName        string          `json:"file_name"`
	ID              Number          `json:"id"`
	Industry        Number          `json:"industry"`
	IndustryName    string          `json:"industry_name"`
	LinkMan         string          `json:"link_man"`
	LinkMethod      string          `json:"link_method"`
	OweMonitor      json.RawMessage `json:"owe_monitor"`
	OweRemind       json.RawMessage `json:"owe_remind"`
	Remark          string          `json:"remark"`
}

type WebIscmAppServiceViewDeviceModelOutputDeviceTypeListItem struct {
	IsRemoteUpgrade Number `json:"is_remote_upgrade"`
	SysID           string `json:"sys_id"`
	SysName         string `json:"sys_name"`
	TypeCode        Number `json:"type_code"`
	TypeID          Number `json:"type_id"`
	TypeName        string `json:"type_name"`
	TypeNameEn      string `json:"type_name_en"`
	UpdateDate      string `json:"update_date"`
	ValidFlag       Number `json:"valid_flag"`
}

type WebIscmAppServiceViewDeviceModelOutputSysTypeListItem struct {
	CodeName   string          `json:"code_name"`
	CodeValue  string          `json:"code_value"`
	CodeValue2 json.RawMessage `json:"code_value2"`
}

type WebIscmAppServiceViewDeviceParameterOutput struct {
	PageDataList []WebIscmAppServiceViewDeviceParameterOutputPageDataListItem `json:"pageDataList"`
}

type WebIscmAppServiceViewDeviceParameterOutputPageDataListItem struct {
	AapProtocolNum           string `json:"aap_protocol_num"`
	AapProtocolVersion       string `json:"aap_protocol_version"`
	ComType                  string `json:"com_type"`
	CountryId                Number `json:"country_id"`
	CountryName              string `json:"country_name"`
	DeviceModel              string `json:"device_model"`
	DeviceModelId            string `json:"device_model_id"`
	GridTypeId               Number `json:"grid_type_id"`
	IacProtocolNum           string `json:"iac_protocol_num"`
	IacProtocolVersion       string `json:"iac_protocol_version"`
	Id                       Number `json:"id"`
	IsCountryCheck           Bool   `json:"is_country_check"`
	IsReadSet                Bool   `json:"is_read_set"`
	IsReset                  Bool   `json:"is_reset"`
	IsThirdParty             Bool   `json:"is_third_party"`
	IsUseProtocolGetTemplate Bool   `json:"is_use_protocol_get_template"`
	MdspVersion              string `json:"mdsp_version"`
	Remark                   string `json:"remark"`
	SdspVersion              string `json:"sdsp_version"`
	Series                   string `json:"series"`
	SetId                    Number `json:"set_id"`
	TemplateType             Number `json:"template_type"`
	Version                  string `json:"version"`
	SetName                  string `json:"set_name"`
}

func (c *Client) AppServiceCommunicationModuleDetail(ctx context.Context, input AppServiceCommunicationModuleDetailInput) (AppServiceCommunicationModuleDetailOutput, error) {
	return callTyped[AppServiceCommunicationModuleDetailOutput](ctx, c, AppServiceCommunicationModuleDetail, input)
}

func (c *Client) AppServiceDevicePointsDataFromMySql(ctx context.Context, input AppServiceDevicePointsDataFromMySqlInput) (AppServiceDevicePointsDataFromMySqlOutput, error) {
	return callTyped[AppServiceDevicePointsDataFromMySqlOutput](ctx, c, AppServiceDevicePointsDataFromMySql, input)
}

func (c *Client) AppServiceEnergyTrend(ctx context.Context) (AppServiceEnergyTrendOutput, error) {
	return callTyped[AppServiceEnergyTrendOutput](ctx, c, AppServiceEnergyTrend, nil)
}

func (c *Client) AppServiceExportParamSettingValPDF(ctx context.Context, input AppServiceExportParamSettingValPDFInput) (AppServiceExportParamSettingValPDFOutput, error) {
	return callTyped[AppServiceExportParamSettingValPDFOutput](ctx, c, AppServiceExportParamSettingValPDF, input)
}

func (c *Client) AppServiceExportPlantReportPDF(ctx context.Context, input AppServiceExportPlantReportPDFInput) (AppServiceExportPlantReportPDFOutput, error) {
	return callTyped[AppServiceExportPlantReportPDFOutput](ctx, c, AppServiceExportPlantReportPDF, input)
}

func (c *Client) AppServiceFindCodeValueList(ctx context.Context, input AppServiceFindCodeValueListInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceFindCodeValueList, input)
}

func (c *Client) AppServiceFindEnvironmentInfo(ctx context.Context, input AppServiceFindEnvironmentInfoInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceFindEnvironmentInfo, input)
}

func (c *Client) AppServiceFindPsType(ctx context.Context, input AppServiceFindPsTypeInput) (AppServiceFindPsTypeOutput, error) {
	return callTyped[AppServiceFindPsTypeOutput](ctx, c, AppServiceFindPsType, input)
}

func (c *Client) AppServiceGetAPIServiceInfo(ctx context.Context) (AppServiceGetAPIServiceInfoOutput, error) {
	return callTyped[AppServiceGetAPIServiceInfoOutput](ctx, c, AppServiceGetAPIServiceInfo, nil)
}

func (c *Client) AppServiceGetAllDeviceByPsId(ctx context.Context, input AppServiceGetAllDeviceByPsIdInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceGetAllDeviceByPsId, input)
}

func (c *Client) AppServiceGetAllPowerDeviceSetName(ctx context.Context) (AppServiceGetAllPowerDeviceSetNameOutput, error) {
	return callTyped[AppServiceGetAllPowerDeviceSetNameOutput](ctx, c, AppServiceGetAllPowerDeviceSetName, nil)
}

func (c *Client) AppServiceGetAllPowerRobotViewInfoByPsId(ctx context.Context, input AppServiceGetAllPowerRobotViewInfoByPsIdInput) (AppServiceGetAllPowerRobotViewInfoByPsIdOutput, error) {
	return callTyped[AppServiceGetAllPowerRobotViewInfoByPsIdOutput](ctx, c, AppServiceGetAllPowerRobotViewInfoByPsId, input)
}

func (c *Client) AppServiceGetAllPsIdByOrgIds(ctx context.Context, input AppServiceGetAllPsIdByOrgIdsInput) (AppServiceGetAllPsIdByOrgIdsOutput, error) {
	return callTyped[AppServiceGetAllPsIdByOrgIdsOutput](ctx, c, AppServiceGetAllPsIdByOrgIds, input)
}

func (c *Client) AppServiceGetAreaList(ctx context.Context) (AppServiceGetAreaListOutput, error) {
	return callTyped[AppServiceGetAreaListOutput](ctx, c, AppServiceGetAreaList, nil)
}

func (c *Client) AppServiceGetBatchNewestPointData(ctx context.Context, input AppServiceGetBatchNewestPointDataInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceGetBatchNewestPointData, input)
}

func (c *Client) AppServiceGetChnnlListByPsId(ctx context.Context, input AppServiceGetChnnlListByPsIdInput) (AppServiceGetChnnlListByPsIdOutput, error) {
	return callTyped[AppServiceGetChnnlListByPsIdOutput](ctx, c, AppServiceGetChnnlListByPsId, input)
}

func (c *Client) AppServiceGetCloudList(ctx context.Context) (AppServiceGetCloudListOutput, error) {
	return callTyped[AppServiceGetCloudListOutput](ctx, c, AppServiceGetCloudList, nil)
}

func (c *Client) AppServiceGetCommunicationDeviceConfigInfo(ctx context.Context) (AppServiceGetCommunicationDeviceConfigInfoOutput, error) {
	return callTyped[AppServiceGetCommunicationDeviceConfigInfoOutput](ctx, c, AppServiceGetCommunicationDeviceConfigInfo, nil)
}

func (c *Client) AppServiceGetCustomerList(ctx context.Context) (AppServiceGetCustomerListOutput, error) {
	return callTyped[AppServiceGetCustomerListOutput](ctx, c, AppServiceGetCustomerList, nil)
}

func (c *Client) AppServiceGetDevInstalledPowerByPsId(ctx context.Context, input AppServiceGetDevInstalledPowerByPsIdInput) (AppServiceGetDevInstalledPowerByPsIdOutput, error) {
	return callTyped[AppServiceGetDevInstalledPowerByPsIdOutput](ctx, c, AppServiceGetDevInstalledPowerByPsId, input)
}

func (c *Client) AppServiceGetDevRecord(ctx context.Context, input AppServiceGetDevRecordInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceGetDevRecord, input)
}

func (c *Client) AppServiceGetDeviceList(ctx context.Context, input AppServiceGetDeviceListInput) (AppServiceGetDeviceListOutput, error) {
	return callTyped[AppServiceGetDeviceListOutput](ctx, c, AppServiceGetDeviceList, input)
}

func (c *Client) AppServiceGetDeviceModelInfoList(ctx context.Context) (AppServiceGetDeviceModelInfoListOutput, error) {
	return callTyped[AppServiceGetDeviceModelInfoListOutput](ctx, c, AppServiceGetDeviceModelInfoList, nil)
}

func (c *Client) AppServiceGetDevicePointMinuteDataList(ctx context.Context, input AppServiceGetDevicePointMinuteDataListInput) (AppServiceGetDevicePointMinuteDataListOutput, error) {
	return callTyped[AppServiceGetDevicePointMinuteDataListOutput](ctx, c, AppServiceGetDevicePointMinuteDataList, input)
}

func (c *Client) AppServiceGetDevicePoints(ctx context.Context, input AppServiceGetDevicePointsInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceGetDevicePoints, input)
}

func (c *Client) AppServiceGetDeviceTypeInfoList(ctx context.Context) (AppServiceGetDeviceTypeInfoListOutput, error) {
	return callTyped[AppServiceGetDeviceTypeInfoListOutput](ctx, c, AppServiceGetDeviceTypeInfoList, nil)
}

func (c *Client) AppServiceGetDeviceTypeList(ctx context.Context) (AppServiceGetDeviceTypeListOutput, error) {
	return callTyped[AppServiceGetDeviceTypeListOutput](ctx, c, AppServiceGetDeviceTypeList, nil)
}

func (c *Client) AppServiceGetEncryptPublicKey(ctx context.Context) (AppServiceGetEncryptPublicKeyOutput, error) {
	return callTyped[AppServiceGetEncryptPublicKeyOutput](ctx, c, AppServiceGetEncryptPublicKey, nil)
}

func (c *Client) AppServiceGetFaultCount(ctx context.Context) (AppServiceGetFaultCountOutput, error) {
	return callTyped[AppServiceGetFaultCountOutput](ctx, c, AppServiceGetFaultCount, nil)
}

func (c *Client) AppServiceGetFaultDetail(ctx context.Context, input AppServiceGetFaultDetailInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceGetFaultDetail, input)
}

func (c *Client) AppServiceGetFaultMsgByFaultCode(ctx context.Context, input AppServiceGetFaultMsgByFaultCodeInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceGetFaultMsgByFaultCode, input)
}

func (c *Client) AppServiceGetFaultMsgListWithYYYYMM(ctx context.Context) (AppServiceGetFaultMsgListWithYYYYMMOutput, error) {
	return callTyped[AppServiceGetFaultMsgListWithYYYYMMOutput](ctx, c, AppServiceGetFaultMsgListWithYYYYMM, nil)
}

func (c *Client) AppServiceGetHistoryInfo(ctx context.Context, input AppServiceGetHistoryInfoInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceGetHistoryInfo, input)
}

func (c *Client) AppServiceGetHouseholdStoragePsReport(ctx context.Context, input AppServiceGetHouseholdStoragePsReportInput) (AppServiceGetHouseholdStoragePsReportOutput, error) {
	return callTyped[AppServiceGetHouseholdStoragePsReportOutput](ctx, c, AppServiceGetHouseholdStoragePsReport, input)
}

func (c *Client) AppServiceGetIncomeSettingInfos(ctx context.Context, input AppServiceGetIncomeSettingInfosInput) (AppServiceGetIncomeSettingInfosOutput, error) {
	return callTyped[AppServiceGetIncomeSettingInfosOutput](ctx, c, AppServiceGetIncomeSettingInfos, input)
}

func (c *Client) AppServiceGetInstallInfoList(ctx context.Context) (AppServiceGetInstallInfoListOutput, error) {
	return callTyped[AppServiceGetInstallInfoListOutput](ctx, c, AppServiceGetInstallInfoList, nil)
}

func (c *Client) AppServiceGetInstallerInfoByDealerOrgCodeOrId(ctx context.Context, input AppServiceGetInstallerInfoByDealerOrgCodeOrIdInput) (AppServiceGetInstallerInfoByDealerOrgCodeOrIdOutput, error) {
	return callTyped[AppServiceGetInstallerInfoByDealerOrgCodeOrIdOutput](ctx, c, AppServiceGetInstallerInfoByDealerOrgCodeOrId, input)
}

func (c *Client) AppServiceGetInvertDataList(ctx context.Context) (AppServiceGetInvertDataListOutput, error) {
	return callTyped[AppServiceGetInvertDataListOutput](ctx, c, AppServiceGetInvertDataList, nil)
}

func (c *Client) AppServiceGetKpiInfo(ctx context.Context) (AppServiceGetKpiInfoOutput, error) {
	return callTyped[AppServiceGetKpiInfoOutput](ctx, c, AppServiceGetKpiInfo, nil)
}

func (c *Client) AppServiceGetListMiFromHBase(ctx context.Context, input AppServiceGetListMiFromHBaseInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceGetListMiFromHBase, input)
}

func (c *Client) AppServiceGetModuleLogTaskList(ctx context.Context) (AppServiceGetModuleLogTaskListOutput, error) {
	return callTyped[AppServiceGetModuleLogTaskListOutput](ctx, c, AppServiceGetModuleLogTaskList, nil)
}

func (c *Client) AppServiceGetOSSConfig(ctx context.Context) (AppServiceGetOSSConfigOutput, error) {
	return callTyped[AppServiceGetOSSConfigOutput](ctx, c, AppServiceGetOSSConfig, nil)
}

func (c *Client) AppServiceGetOrderDetail(ctx context.Context, input AppServiceGetOrderDetailInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceGetOrderDetail, input)
}

func (c *Client) AppServiceGetOrderStatistics(ctx context.Context) (AppServiceGetOrderStatisticsOutput, error) {
	return callTyped[AppServiceGetOrderStatisticsOutput](ctx, c, AppServiceGetOrderStatistics, nil)
}

func (c *Client) AppServiceGetOrgListByName(ctx context.Context) (AppServiceGetOrgListByNameOutput, error) {
	return callTyped[AppServiceGetOrgListByNameOutput](ctx, c, AppServiceGetOrgListByName, nil)
}

func (c *Client) AppServiceGetOrgListByUserId(ctx context.Context) (AppServiceGetOrgListByUserIdOutput, error) {
	return callTyped[AppServiceGetOrgListByUserIdOutput](ctx, c, AppServiceGetOrgListByUserId, nil)
}

func (c *Client) AppServiceGetOrgListForUser(ctx context.Context) (AppServiceGetOrgListForUserOutput, error) {
	return callTyped[AppServiceGetOrgListForUserOutput](ctx, c, AppServiceGetOrgListForUser, nil)
}

func (c *Client) AppServiceGetOssObjectStream(ctx context.Context) (AppServiceGetOssObjectStreamOutput, error) {
	return callTyped[AppServiceGetOssObjectStreamOutput](ctx, c, AppServiceGetOssObjectStream, nil)
}

func (c *Client) AppServiceGetOwnerFaultConfigList(ctx context.Context) (AppServiceGetOwnerFaultConfigListOutput, error) {
	return callTyped[AppServiceGetOwnerFaultConfigListOutput](ctx, c, AppServiceGetOwnerFaultConfigList, nil)
}

func (c *Client) AppServiceGetPListinfoFromMysql(ctx context.Context, input AppServiceGetPListinfoFromMysqlInput) (AppServiceGetPListinfoFromMysqlOutput, error) {
	return callTyped[AppServiceGetPListinfoFromMysqlOutput](ctx, c, AppServiceGetPListinfoFromMysql, input)
}

func (c *Client) AppServiceGetParamSetTemplatePointInfo(ctx context.Context, input AppServiceGetParamSetTemplatePointInfoInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceGetParamSetTemplatePointInfo, input)
}

func (c *Client) AppServiceGetPhotoInfo(ctx context.Context) (AppServiceGetPhotoInfoOutput, error) {
	return callTyped[AppServiceGetPhotoInfoOutput](ctx, c, AppServiceGetPhotoInfo, nil)
}

func (c *Client) AppServiceGetPlantReportPDFList(ctx context.Context, input AppServiceGetPlantReportPDFListInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceGetPlantReportPDFList, input)
}

func (c *Client) AppServiceGetPowerChargeSettingInfo(ctx context.Context, input AppServiceGetPowerChargeSettingInfoInput) (AppServiceGetPowerChargeSettingInfoOutput, error) {
	return callTyped[AppServiceGetPowerChargeSettingInfoOutput](ctx, c, AppServiceGetPowerChargeSettingInfo, input)
}

func (c *Client) AppServiceGetPowerDeviceModelTechList(ctx context.Context, input AppServiceGetPowerDeviceModelTechListInput) (AppServiceGetPowerDeviceModelTechListOutput, error) {
	return callTyped[AppServiceGetPowerDeviceModelTechListOutput](ctx, c, AppServiceGetPowerDeviceModelTechList, input)
}

func (c *Client) AppServiceGetPowerDeviceModelTree(ctx context.Context, input AppServiceGetPowerDeviceModelTreeInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceGetPowerDeviceModelTree, input)
}

func (c *Client) AppServiceGetPowerDevicePointInfo(ctx context.Context, input AppServiceGetPowerDevicePointInfoInput) (AppServiceGetPowerDevicePointInfoOutput, error) {
	return callTyped[AppServiceGetPowerDevicePointInfoOutput](ctx, c, AppServiceGetPowerDevicePointInfo, input)
}

func (c *Client) AppServiceGetPowerDevicePointNames(ctx context.Context, input AppServiceGetPowerDevicePointNamesInput) (AppServiceGetPowerDevicePointNamesOutput, error) {
	return callTyped[AppServiceGetPowerDevicePointNamesOutput](ctx, c, AppServiceGetPowerDevicePointNames, input)
}

func (c *Client) AppServiceGetPowerDeviceSetTaskDetailList(ctx context.Context, input AppServiceGetPowerDeviceSetTaskDetailListInput) (AppServiceGetPowerDeviceSetTaskDetailListOutput, error) {
	return callTyped[AppServiceGetPowerDeviceSetTaskDetailListOutput](ctx, c, AppServiceGetPowerDeviceSetTaskDetailList, input)
}

func (c *Client) AppServiceGetPowerDeviceSetTaskList(ctx context.Context, input AppServiceGetPowerDeviceSetTaskListInput) (AppServiceGetPowerDeviceSetTaskListOutput, error) {
	return callTyped[AppServiceGetPowerDeviceSetTaskListOutput](ctx, c, AppServiceGetPowerDeviceSetTaskList, input)
}

func (c *Client) AppServiceGetPowerSettingCharges(ctx context.Context) (AppServiceGetPowerSettingChargesOutput, error) {
	return callTyped[AppServiceGetPowerSettingChargesOutput](ctx, c, AppServiceGetPowerSettingCharges, nil)
}

func (c *Client) AppServiceGetPowerStationBasicInfo(ctx context.Context, input AppServiceGetPowerStationBasicInfoInput) (AppServiceGetPowerStationBasicInfoOutput, error) {
	return callTyped[AppServiceGetPowerStationBasicInfoOutput](ctx, c, AppServiceGetPowerStationBasicInfo, input)
}

func (c *Client) AppServiceGetPowerStationData(ctx context.Context, input AppServiceGetPowerStationDataInput) (AppServiceGetPowerStationDataOutput, error) {
	return callTyped[AppServiceGetPowerStationDataOutput](ctx, c, AppServiceGetPowerStationData, input)
}

func (c *Client) AppServiceGetPowerStationForHousehold(ctx context.Context, input AppServiceGetPowerStationForHouseholdInput) (AppServiceGetPowerStationForHouseholdOutput, error) {
	return callTyped[AppServiceGetPowerStationForHouseholdOutput](ctx, c, AppServiceGetPowerStationForHousehold, input)
}

func (c *Client) AppServiceGetPowerStationInfo(ctx context.Context, input AppServiceGetPowerStationInfoInput) (AppServiceGetPowerStationInfoOutput, error) {
	return callTyped[AppServiceGetPowerStationInfoOutput](ctx, c, AppServiceGetPowerStationInfo, input)
}

func (c *Client) AppServiceGetPowerStatistics(ctx context.Context, input AppServiceGetPowerStatisticsInput) (AppServiceGetPowerStatisticsOutput, error) {
	return callTyped[AppServiceGetPowerStatisticsOutput](ctx, c, AppServiceGetPowerStatistics, input)
}

func (c *Client) AppServiceGetPowerTrendDayData(ctx context.Context, input AppServiceGetPowerTrendDayDataInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceGetPowerTrendDayData, input)
}

func (c *Client) AppServiceGetPsDataSupplementTaskList(ctx context.Context) (AppServiceGetPsDataSupplementTaskListOutput, error) {
	return callTyped[AppServiceGetPsDataSupplementTaskListOutput](ctx, c, AppServiceGetPsDataSupplementTaskList, nil)
}

func (c *Client) AppServiceGetPsDetail(ctx context.Context, input AppServiceGetPsDetailInput) (AppServiceGetPsDetailOutput, error) {
	return callTyped[AppServiceGetPsDetailOutput](ctx, c, AppServiceGetPsDetail, input)
}

func (c *Client) AppServiceGetPsDetailForSinglePage(ctx context.Context, input AppServiceGetPsDetailForSinglePageInput) (AppServiceGetPsDetailForSinglePageOutput, error) {
	return callTyped[AppServiceGetPsDetailForSinglePageOutput](ctx, c, AppServiceGetPsDetailForSinglePage, input)
}

func (c *Client) AppServiceGetPsDetailWithPsType(ctx context.Context, input AppServiceGetPsDetailWithPsTypeInput) (AppServiceGetPsDetailWithPsTypeOutput, error) {
	return callTyped[AppServiceGetPsDetailWithPsTypeOutput](ctx, c, AppServiceGetPsDetailWithPsType, input)
}

func (c *Client) AppServiceGetPsHealthState(ctx context.Context, input AppServiceGetPsHealthStateInput) (AppServiceGetPsHealthStateOutput, error) {
	return callTyped[AppServiceGetPsHealthStateOutput](ctx, c, AppServiceGetPsHealthState, input)
}

func (c *Client) AppServiceGetPsInstallerByPsId(ctx context.Context, input AppServiceGetPsInstallerByPsIdInput) (AppServiceGetPsInstallerByPsIdOutput, error) {
	return callTyped[AppServiceGetPsInstallerByPsIdOutput](ctx, c, AppServiceGetPsInstallerByPsId, input)
}

func (c *Client) AppServiceGetPsInstallerOrgInfoByPsId(ctx context.Context, input AppServiceGetPsInstallerOrgInfoByPsIdInput) (AppServiceGetPsInstallerOrgInfoByPsIdOutput, error) {
	return callTyped[AppServiceGetPsInstallerOrgInfoByPsIdOutput](ctx, c, AppServiceGetPsInstallerOrgInfoByPsId, input)
}

func (c *Client) AppServiceGetPsList(ctx context.Context) (AppServiceGetPsListOutput, error) {
	return callTyped[AppServiceGetPsListOutput](ctx, c, AppServiceGetPsList, nil)
}

func (c *Client) AppServiceGetPsListByName(ctx context.Context) (AppServiceGetPsListByNameOutput, error) {
	return callTyped[AppServiceGetPsListByNameOutput](ctx, c, AppServiceGetPsListByName, nil)
}

func (c *Client) AppServiceGetPsListForPsDataByPsId(ctx context.Context, input AppServiceGetPsListForPsDataByPsIdInput) (AppServiceGetPsListForPsDataByPsIdOutput, error) {
	return callTyped[AppServiceGetPsListForPsDataByPsIdOutput](ctx, c, AppServiceGetPsListForPsDataByPsId, input)
}

func (c *Client) AppServiceGetPsListStaticData(ctx context.Context) (AppServiceGetPsListStaticDataOutput, error) {
	return callTyped[AppServiceGetPsListStaticDataOutput](ctx, c, AppServiceGetPsListStaticData, nil)
}

func (c *Client) AppServiceGetPsReport(ctx context.Context, input AppServiceGetPsReportInput) (AppServiceGetPsReportOutput, error) {
	return callTyped[AppServiceGetPsReportOutput](ctx, c, AppServiceGetPsReport, input)
}

func (c *Client) AppServiceGetPsUser(ctx context.Context) (AppServiceGetPsUserOutput, error) {
	return callTyped[AppServiceGetPsUserOutput](ctx, c, AppServiceGetPsUser, nil)
}

func (c *Client) AppServiceGetPsWeatherList(ctx context.Context, input AppServiceGetPsWeatherListInput) (AppServiceGetPsWeatherListOutput, error) {
	return callTyped[AppServiceGetPsWeatherListOutput](ctx, c, AppServiceGetPsWeatherList, input)
}

func (c *Client) AppServiceGetRegionalTree(ctx context.Context) (AppServiceGetRegionalTreeOutput, error) {
	return callTyped[AppServiceGetRegionalTreeOutput](ctx, c, AppServiceGetRegionalTree, nil)
}

func (c *Client) AppServiceGetRemoteParamSettingList(ctx context.Context, input AppServiceGetRemoteParamSettingListInput) (AppServiceGetRemoteParamSettingListOutput, error) {
	return callTyped[AppServiceGetRemoteParamSettingListOutput](ctx, c, AppServiceGetRemoteParamSettingList, input)
}

func (c *Client) AppServiceGetRemoteUpgradeDeviceList(ctx context.Context, input AppServiceGetRemoteUpgradeDeviceListInput) (AppServiceGetRemoteUpgradeDeviceListOutput, error) {
	return callTyped[AppServiceGetRemoteUpgradeDeviceListOutput](ctx, c, AppServiceGetRemoteUpgradeDeviceList, input)
}

func (c *Client) AppServiceGetRemoteUpgradeSubTasksList(ctx context.Context, input AppServiceGetRemoteUpgradeSubTasksListInput) (AppServiceGetRemoteUpgradeSubTasksListOutput, error) {
	return callTyped[AppServiceGetRemoteUpgradeSubTasksListOutput](ctx, c, AppServiceGetRemoteUpgradeSubTasksList, input)
}

func (c *Client) AppServiceGetRemoteUpgradeTaskList(ctx context.Context, input AppServiceGetRemoteUpgradeTaskListInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceGetRemoteUpgradeTaskList, input)
}

func (c *Client) AppServiceGetReportData(ctx context.Context, input AppServiceGetReportDataInput) (AppServiceGetReportDataOutput, error) {
	return callTyped[AppServiceGetReportDataOutput](ctx, c, AppServiceGetReportData, input)
}

func (c *Client) AppServiceGetReportEmailConfigInfo(ctx context.Context) (AppServiceGetReportEmailConfigInfoOutput, error) {
	return callTyped[AppServiceGetReportEmailConfigInfoOutput](ctx, c, AppServiceGetReportEmailConfigInfo, nil)
}

func (c *Client) AppServiceGetRobotDynamicCleaningView(ctx context.Context, input AppServiceGetRobotDynamicCleaningViewInput) (AppServiceGetRobotDynamicCleaningViewOutput, error) {
	return callTyped[AppServiceGetRobotDynamicCleaningViewOutput](ctx, c, AppServiceGetRobotDynamicCleaningView, input)
}

func (c *Client) AppServiceGetSendReportConfigCron(ctx context.Context) (AppServiceGetSendReportConfigCronOutput, error) {
	return callTyped[AppServiceGetSendReportConfigCronOutput](ctx, c, AppServiceGetSendReportConfigCron, nil)
}

func (c *Client) AppServiceGetSnConnectionInfo(ctx context.Context, input AppServiceGetSnConnectionInfoInput) (AppServiceGetSnConnectionInfoOutput, error) {
	return callTyped[AppServiceGetSnConnectionInfoOutput](ctx, c, AppServiceGetSnConnectionInfo, input)
}

func (c *Client) AppServiceGetSungwsGlobalConfigCache(ctx context.Context) (AppServiceGetSungwsGlobalConfigCacheOutput, error) {
	return callTyped[AppServiceGetSungwsGlobalConfigCacheOutput](ctx, c, AppServiceGetSungwsGlobalConfigCache, nil)
}

func (c *Client) AppServiceGetSysMsg(ctx context.Context) (AppServiceGetSysMsgOutput, error) {
	return callTyped[AppServiceGetSysMsgOutput](ctx, c, AppServiceGetSysMsg, nil)
}

func (c *Client) AppServiceGetTemplateList(ctx context.Context) (AppServiceGetTemplateListOutput, error) {
	return callTyped[AppServiceGetTemplateListOutput](ctx, c, AppServiceGetTemplateList, nil)
}

func (c *Client) AppServiceGetUpTimePoint(ctx context.Context) (AppServiceGetUpTimePointOutput, error) {
	return callTyped[AppServiceGetUpTimePointOutput](ctx, c, AppServiceGetUpTimePoint, nil)
}

func (c *Client) AppServiceGetUserList(ctx context.Context) (AppServiceGetUserListOutput, error) {
	return callTyped[AppServiceGetUserListOutput](ctx, c, AppServiceGetUserList, nil)
}

func (c *Client) AppServiceGetUserPsOrderList(ctx context.Context) (AppServiceGetUserPsOrderListOutput, error) {
	return callTyped[AppServiceGetUserPsOrderListOutput](ctx, c, AppServiceGetUserPsOrderList, nil)
}

func (c *Client) AppServiceListOssFiles(ctx context.Context, input AppServiceListOssFilesInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceListOssFiles, input)
}

func (c *Client) AppServiceLogin(ctx context.Context, input AppServiceLoginInput) (AppServiceLoginOutput, error) {
	return callTyped[AppServiceLoginOutput](ctx, c, AppServiceLogin, input)
}

func (c *Client) AppServicePowerDevicePointList(ctx context.Context) (AppServicePowerDevicePointListOutput, error) {
	return callTyped[AppServicePowerDevicePointListOutput](ctx, c, AppServicePowerDevicePointList, nil)
}

func (c *Client) AppServicePsForcastInfo(ctx context.Context, input AppServicePsForcastInfoInput) (AppServicePsForcastInfoOutput, error) {
	return callTyped[AppServicePsForcastInfoOutput](ctx, c, AppServicePsForcastInfo, input)
}

func (c *Client) AppServicePsHourPointsValue(ctx context.Context, input AppServicePsHourPointsValueInput) (AppServicePsHourPointsValueOutput, error) {
	return callTyped[AppServicePsHourPointsValueOutput](ctx, c, AppServicePsHourPointsValue, input)
}

func (c *Client) AppServiceQueryAllPsIdAndName(ctx context.Context) (AppServiceQueryAllPsIdAndNameOutput, error) {
	return callTyped[AppServiceQueryAllPsIdAndNameOutput](ctx, c, AppServiceQueryAllPsIdAndName, nil)
}

func (c *Client) AppServiceQueryBatchCreatePsTaskList(ctx context.Context) (AppServiceQueryBatchCreatePsTaskListOutput, error) {
	return callTyped[AppServiceQueryBatchCreatePsTaskListOutput](ctx, c, AppServiceQueryBatchCreatePsTaskList, nil)
}

func (c *Client) AppServiceQueryDeviceInfo(ctx context.Context, input AppServiceQueryDeviceInfoInput) (AppServiceQueryDeviceInfoOutput, error) {
	return callTyped[AppServiceQueryDeviceInfoOutput](ctx, c, AppServiceQueryDeviceInfo, input)
}

func (c *Client) AppServiceQueryDeviceInfoForApp(ctx context.Context, input AppServiceQueryDeviceInfoForAppInput) (AppServiceQueryDeviceInfoForAppOutput, error) {
	return callTyped[AppServiceQueryDeviceInfoForAppOutput](ctx, c, AppServiceQueryDeviceInfoForApp, input)
}

func (c *Client) AppServiceQueryDeviceList(ctx context.Context, input AppServiceQueryDeviceListInput) (AppServiceQueryDeviceListOutput, error) {
	return callTyped[AppServiceQueryDeviceListOutput](ctx, c, AppServiceQueryDeviceList, input)
}

func (c *Client) AppServiceQueryDeviceListByUserId(ctx context.Context) (AppServiceQueryDeviceListByUserIdOutput, error) {
	return callTyped[AppServiceQueryDeviceListByUserIdOutput](ctx, c, AppServiceQueryDeviceListByUserId, nil)
}

func (c *Client) AppServiceQueryDeviceListForApp(ctx context.Context, input AppServiceQueryDeviceListForAppInput) (AppServiceQueryDeviceListForAppOutput, error) {
	return callTyped[AppServiceQueryDeviceListForAppOutput](ctx, c, AppServiceQueryDeviceListForApp, input)
}

func (c *Client) AppServiceQueryDevicePointDayMonthYearDataList(ctx context.Context, input AppServiceQueryDevicePointDayMonthYearDataListInput) (AppServiceQueryDevicePointDayMonthYearDataListOutput, error) {
	return callTyped[AppServiceQueryDevicePointDayMonthYearDataListOutput](ctx, c, AppServiceQueryDevicePointDayMonthYearDataList, input)
}

func (c *Client) AppServiceQueryDevicePointMinuteDataList(ctx context.Context, input AppServiceQueryDevicePointMinuteDataListInput) (AppServiceQueryDevicePointMinuteDataListOutput, error) {
	return callTyped[AppServiceQueryDevicePointMinuteDataListOutput](ctx, c, AppServiceQueryDevicePointMinuteDataList, input)
}

func (c *Client) AppServiceQueryDevicePointsDayMonthYearDataList(ctx context.Context, input AppServiceQueryDevicePointsDayMonthYearDataListInput) (AppServiceQueryDevicePointsDayMonthYearDataListOutput, error) {
	return callTyped[AppServiceQueryDevicePointsDayMonthYearDataListOutput](ctx, c, AppServiceQueryDevicePointsDayMonthYearDataList, input)
}

func (c *Client) AppServiceQueryDeviceRealTimeDataByPsKeys(ctx context.Context, input AppServiceQueryDeviceRealTimeDataByPsKeysInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceQueryDeviceRealTimeDataByPsKeys, input)
}

func (c *Client) AppServiceQueryFaultTypeByDevice(ctx context.Context) (AppServiceQueryFaultTypeByDeviceOutput, error) {
	return callTyped[AppServiceQueryFaultTypeByDeviceOutput](ctx, c, AppServiceQueryFaultTypeByDevice, nil)
}

func (c *Client) AppServiceQueryFaultTypeByDevicePage(ctx context.Context) (AppServiceQueryFaultTypeByDevicePageOutput, error) {
	return callTyped[AppServiceQueryFaultTypeByDevicePageOutput](ctx, c, AppServiceQueryFaultTypeByDevicePage, nil)
}

func (c *Client) AppServiceQueryFirmwareFilesPage(ctx context.Context) (AppServiceQueryFirmwareFilesPageOutput, error) {
	return callTyped[AppServiceQueryFirmwareFilesPageOutput](ctx, c, AppServiceQueryFirmwareFilesPage, nil)
}

func (c *Client) AppServiceQueryInverterModelList(ctx context.Context) (AppServiceQueryInverterModelListOutput, error) {
	return callTyped[AppServiceQueryInverterModelListOutput](ctx, c, AppServiceQueryInverterModelList, nil)
}

func (c *Client) AppServiceQueryMutiPointDataList(ctx context.Context, input AppServiceQueryMutiPointDataListInput) (AppServiceQueryMutiPointDataListOutput, error) {
	return callTyped[AppServiceQueryMutiPointDataListOutput](ctx, c, AppServiceQueryMutiPointDataList, input)
}

func (c *Client) AppServiceQueryParamSettingTask(ctx context.Context, input AppServiceQueryParamSettingTaskInput) (AppServiceQueryParamSettingTaskOutput, error) {
	return callTyped[AppServiceQueryParamSettingTaskOutput](ctx, c, AppServiceQueryParamSettingTask, input)
}

func (c *Client) AppServiceQueryPowerStationInfo(ctx context.Context, input AppServiceQueryPowerStationInfoInput) (AppServiceQueryPowerStationInfoOutput, error) {
	return callTyped[AppServiceQueryPowerStationInfoOutput](ctx, c, AppServiceQueryPowerStationInfo, input)
}

func (c *Client) AppServiceQueryPsIdList(ctx context.Context) (AppServiceQueryPsIdListOutput, error) {
	return callTyped[AppServiceQueryPsIdListOutput](ctx, c, AppServiceQueryPsIdList, nil)
}

func (c *Client) AppServiceQueryPsNameByPsId(ctx context.Context, input AppServiceQueryPsNameByPsIdInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceQueryPsNameByPsId, input)
}

func (c *Client) AppServiceQueryPsProfit(ctx context.Context, input AppServiceQueryPsProfitInput) (AppServiceQueryPsProfitOutput, error) {
	return callTyped[AppServiceQueryPsProfitOutput](ctx, c, AppServiceQueryPsProfit, input)
}

func (c *Client) AppServiceQueryPsStructureList(ctx context.Context, input AppServiceQueryPsStructureListInput) (AppServiceQueryPsStructureListOutput, error) {
	return callTyped[AppServiceQueryPsStructureListOutput](ctx, c, AppServiceQueryPsStructureList, input)
}

func (c *Client) AppServiceQuerySysAdvancedParam(ctx context.Context, input AppServiceQuerySysAdvancedParamInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, AppServiceQuerySysAdvancedParam, input)
}

func (c *Client) AppServiceQueryUnitList(ctx context.Context) (AppServiceQueryUnitListOutput, error) {
	return callTyped[AppServiceQueryUnitListOutput](ctx, c, AppServiceQueryUnitList, nil)
}

func (c *Client) AppServiceQueryUserList(ctx context.Context) (AppServiceQueryUserListOutput, error) {
	return callTyped[AppServiceQueryUserListOutput](ctx, c, AppServiceQueryUserList, nil)
}

func (c *Client) AppServiceReportList(ctx context.Context, input AppServiceReportListInput) (AppServiceReportListOutput, error) {
	return callTyped[AppServiceReportListOutput](ctx, c, AppServiceReportList, input)
}

func (c *Client) AppServiceShowInverterByUnit(ctx context.Context) (AppServiceShowInverterByUnitOutput, error) {
	return callTyped[AppServiceShowInverterByUnitOutput](ctx, c, AppServiceShowInverterByUnit, nil)
}

func (c *Client) AppServiceStationsPointReport(ctx context.Context, input AppServiceStationsPointReportInput) (AppServiceStationsPointReportOutput, error) {
	return callTyped[AppServiceStationsPointReportOutput](ctx, c, AppServiceStationsPointReport, input)
}

func (c *Client) MttvScreenServiceEnergyEquivalentHoursRanking(ctx context.Context) (MttvScreenServiceEnergyEquivalentHoursRankingOutput, error) {
	return callTyped[MttvScreenServiceEnergyEquivalentHoursRankingOutput](ctx, c, MttvScreenServiceEnergyEquivalentHoursRanking, nil)
}

func (c *Client) MttvScreenServiceEnergyPowerGenerationTrends(ctx context.Context) (MttvScreenServiceEnergyPowerGenerationTrendsOutput, error) {
	return callTyped[MttvScreenServiceEnergyPowerGenerationTrendsOutput](ctx, c, MttvScreenServiceEnergyPowerGenerationTrends, nil)
}

func (c *Client) MttvScreenServiceGetPsDeviceListValue(ctx context.Context, input MttvScreenServiceGetPsDeviceListValueInput) (MttvScreenServiceGetPsDeviceListValueOutput, error) {
	return callTyped[MttvScreenServiceGetPsDeviceListValueOutput](ctx, c, MttvScreenServiceGetPsDeviceListValue, input)
}

func (c *Client) MttvScreenServiceGetPsKpiForHoursByPsId(ctx context.Context, input MttvScreenServiceGetPsKpiForHoursByPsIdInput) (MttvScreenServiceGetPsKpiForHoursByPsIdOutput, error) {
	return callTyped[MttvScreenServiceGetPsKpiForHoursByPsIdOutput](ctx, c, MttvScreenServiceGetPsKpiForHoursByPsId, input)
}

func (c *Client) MttvScreenServiceGetTheoryAndActualPower(ctx context.Context, input MttvScreenServiceGetTheoryAndActualPowerInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, MttvScreenServiceGetTheoryAndActualPower, input)
}

func (c *Client) MttvScreenServiceOrgPowerReport(ctx context.Context, input MttvScreenServiceOrgPowerReportInput) (MttvScreenServiceOrgPowerReportOutput, error) {
	return callTyped[MttvScreenServiceOrgPowerReportOutput](ctx, c, MttvScreenServiceOrgPowerReport, input)
}

func (c *Client) WebAppServiceGetDevicePointAttrs(ctx context.Context, input WebAppServiceGetDevicePointAttrsInput) (WebAppServiceGetDevicePointAttrsOutput, error) {
	return callTyped[WebAppServiceGetDevicePointAttrsOutput](ctx, c, WebAppServiceGetDevicePointAttrs, input)
}

func (c *Client) WebAppServiceGetDeviceUuid(ctx context.Context, input WebAppServiceGetDeviceUuidInput) (WebAppServiceGetDeviceUuidOutput, error) {
	return callTyped[WebAppServiceGetDeviceUuidOutput](ctx, c, WebAppServiceGetDeviceUuid, input)
}

func (c *Client) WebAppServiceGetInverterInfo(ctx context.Context, input WebAppServiceGetInverterInfoInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, WebAppServiceGetInverterInfo, input)
}

func (c *Client) WebAppServiceGetLoadCurveList(ctx context.Context, input WebAppServiceGetLoadCurveListInput) (WebAppServiceGetLoadCurveListOutput, error) {
	return callTyped[WebAppServiceGetLoadCurveListOutput](ctx, c, WebAppServiceGetLoadCurveList, input)
}

func (c *Client) WebAppServiceGetMqttConfigInfoByAppkey(ctx context.Context, input WebAppServiceGetMqttConfigInfoByAppkeyInput) (WebAppServiceGetMqttConfigInfoByAppkeyOutput, error) {
	return callTyped[WebAppServiceGetMqttConfigInfoByAppkeyOutput](ctx, c, WebAppServiceGetMqttConfigInfoByAppkey, input)
}

func (c *Client) WebAppServiceGetMultiPowers(ctx context.Context, input WebAppServiceGetMultiPowersInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, WebAppServiceGetMultiPowers, input)
}

func (c *Client) WebAppServiceGetPowerTrendDayData(ctx context.Context, input WebAppServiceGetPowerTrendDayDataInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, WebAppServiceGetPowerTrendDayData, input)
}

func (c *Client) WebAppServiceGetPsCBoxDetail(ctx context.Context, input WebAppServiceGetPsCBoxDetailInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, WebAppServiceGetPsCBoxDetail, input)
}

func (c *Client) WebAppServiceGetPsIdState(ctx context.Context, input WebAppServiceGetPsIdStateInput) (WebAppServiceGetPsIdStateOutput, error) {
	return callTyped[WebAppServiceGetPsIdStateOutput](ctx, c, WebAppServiceGetPsIdState, input)
}

func (c *Client) WebAppServiceGetPsList(ctx context.Context) (WebAppServiceGetPsListOutput, error) {
	return callTyped[WebAppServiceGetPsListOutput](ctx, c, WebAppServiceGetPsList, nil)
}

func (c *Client) WebAppServiceGetPsTree(ctx context.Context, input WebAppServiceGetPsTreeInput) (WebAppServiceGetPsTreeOutput, error) {
	return callTyped[WebAppServiceGetPsTreeOutput](ctx, c, WebAppServiceGetPsTree, input)
}

func (c *Client) WebAppServiceGetPsValue(ctx context.Context, input WebAppServiceGetPsValueInput) (WebAppServiceGetPsValueOutput, error) {
	return callTyped[WebAppServiceGetPsValueOutput](ctx, c, WebAppServiceGetPsValue, input)
}

func (c *Client) WebAppServiceGetReportInfoByReportId(ctx context.Context, input WebAppServiceGetReportInfoByReportIdInput) (WebAppServiceGetReportInfoByReportIdOutput, error) {
	return callTyped[WebAppServiceGetReportInfoByReportIdOutput](ctx, c, WebAppServiceGetReportInfoByReportId, input)
}

func (c *Client) WebAppServiceGetReportListByType(ctx context.Context) (WebAppServiceGetReportListByTypeOutput, error) {
	return callTyped[WebAppServiceGetReportListByTypeOutput](ctx, c, WebAppServiceGetReportListByType, nil)
}

func (c *Client) WebAppServiceGetReportPsTree(ctx context.Context, input WebAppServiceGetReportPsTreeInput) (WebAppServiceGetReportPsTreeOutput, error) {
	return callTyped[WebAppServiceGetReportPsTreeOutput](ctx, c, WebAppServiceGetReportPsTree, input)
}

func (c *Client) WebAppServiceGetSelfReportPoint(ctx context.Context) (WebAppServiceGetSelfReportPointOutput, error) {
	return callTyped[WebAppServiceGetSelfReportPointOutput](ctx, c, WebAppServiceGetSelfReportPoint, nil)
}

func (c *Client) WebAppServiceQueryBatteryBoardsList(ctx context.Context, input WebAppServiceQueryBatteryBoardsListInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, WebAppServiceQueryBatteryBoardsList, input)
}

func (c *Client) WebAppServiceQueryFaultCodes(ctx context.Context, input WebAppServiceQueryFaultCodesInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, WebAppServiceQueryFaultCodes, input)
}

func (c *Client) WebAppServiceQueryNounList(ctx context.Context, input WebAppServiceQueryNounListInput) (WebAppServiceQueryNounListOutput, error) {
	return callTyped[WebAppServiceQueryNounListOutput](ctx, c, WebAppServiceQueryNounList, input)
}

func (c *Client) WebAppServiceQueryUserCurveTemplateData(ctx context.Context, input WebAppServiceQueryUserCurveTemplateDataInput) (WebAppServiceQueryUserCurveTemplateDataOutput, error) {
	return callTyped[WebAppServiceQueryUserCurveTemplateDataOutput](ctx, c, WebAppServiceQueryUserCurveTemplateData, input)
}

func (c *Client) WebAppServiceShowPSView(ctx context.Context, input WebAppServiceShowPSViewInput) (WebAppServiceShowPSViewOutput, error) {
	return callTyped[WebAppServiceShowPSViewOutput](ctx, c, WebAppServiceShowPSView, input)
}

func (c *Client) WebAppServiceShowTjReport(ctx context.Context, input WebAppServiceShowTjReportInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, WebAppServiceShowTjReport, input)
}

func (c *Client) WebIscmAppServiceCheckDeviceModel(ctx context.Context) (WebIscmAppServiceCheckDeviceModelOutput, error) {
	return callTyped[WebIscmAppServiceCheckDeviceModelOutput](ctx, c, WebIscmAppServiceCheckDeviceModel, nil)
}

func (c *Client) WebIscmAppServiceContactMessageOpera(ctx context.Context) (WebIscmAppServiceContactMessageOperaOutput, error) {
	return callTyped[WebIscmAppServiceContactMessageOperaOutput](ctx, c, WebIscmAppServiceContactMessageOpera, nil)
}

func (c *Client) WebIscmAppServiceFindImageInputStreamString(ctx context.Context) (WebIscmAppServiceFindImageInputStreamStringOutput, error) {
	return callTyped[WebIscmAppServiceFindImageInputStreamStringOutput](ctx, c, WebIscmAppServiceFindImageInputStreamString, nil)
}

func (c *Client) WebIscmAppServiceGetAllDevTypeList(ctx context.Context) (WebIscmAppServiceGetAllDevTypeListOutput, error) {
	return callTyped[WebIscmAppServiceGetAllDevTypeListOutput](ctx, c, WebIscmAppServiceGetAllDevTypeList, nil)
}

func (c *Client) WebIscmAppServiceGetAuthKey(ctx context.Context) (WebIscmAppServiceGetAuthKeyOutput, error) {
	return callTyped[WebIscmAppServiceGetAuthKeyOutput](ctx, c, WebIscmAppServiceGetAuthKey, nil)
}

func (c *Client) WebIscmAppServiceGetAuthKeyList(ctx context.Context, input WebIscmAppServiceGetAuthKeyListInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, WebIscmAppServiceGetAuthKeyList, input)
}

func (c *Client) WebIscmAppServiceGetCodeByType(ctx context.Context) (WebIscmAppServiceGetCodeByTypeOutput, error) {
	return callTyped[WebIscmAppServiceGetCodeByTypeOutput](ctx, c, WebIscmAppServiceGetCodeByType, nil)
}

func (c *Client) WebIscmAppServiceGetContactMessage(ctx context.Context, input WebIscmAppServiceGetContactMessageInput) (WebIscmAppServiceGetContactMessageOutput, error) {
	return callTyped[WebIscmAppServiceGetContactMessageOutput](ctx, c, WebIscmAppServiceGetContactMessage, input)
}

func (c *Client) WebIscmAppServiceGetDefinitionIdByKey(ctx context.Context) (WebIscmAppServiceGetDefinitionIdByKeyOutput, error) {
	return callTyped[WebIscmAppServiceGetDefinitionIdByKeyOutput](ctx, c, WebIscmAppServiceGetDefinitionIdByKey, nil)
}

func (c *Client) WebIscmAppServiceGetDeploymentList(ctx context.Context) (WebIscmAppServiceGetDeploymentListOutput, error) {
	return callTyped[WebIscmAppServiceGetDeploymentListOutput](ctx, c, WebIscmAppServiceGetDeploymentList, nil)
}

func (c *Client) WebIscmAppServiceGetDeviceFactoryListByIds(ctx context.Context) (WebIscmAppServiceGetDeviceFactoryListByIdsOutput, error) {
	return callTyped[WebIscmAppServiceGetDeviceFactoryListByIdsOutput](ctx, c, WebIscmAppServiceGetDeviceFactoryListByIds, nil)
}

func (c *Client) WebIscmAppServiceGetDeviceModel(ctx context.Context) (WebIscmAppServiceGetDeviceModelOutput, error) {
	return callTyped[WebIscmAppServiceGetDeviceModelOutput](ctx, c, WebIscmAppServiceGetDeviceModel, nil)
}

func (c *Client) WebIscmAppServiceGetDeviceTechnical(ctx context.Context) (WebIscmAppServiceGetDeviceTechnicalOutput, error) {
	return callTyped[WebIscmAppServiceGetDeviceTechnicalOutput](ctx, c, WebIscmAppServiceGetDeviceTechnical, nil)
}

func (c *Client) WebIscmAppServiceGetDeviceType(ctx context.Context) (WebIscmAppServiceGetDeviceTypeOutput, error) {
	return callTyped[WebIscmAppServiceGetDeviceTypeOutput](ctx, c, WebIscmAppServiceGetDeviceType, nil)
}

func (c *Client) WebIscmAppServiceGetDeviceTypeInfoById(ctx context.Context, input WebIscmAppServiceGetDeviceTypeInfoByIdInput) (WebIscmAppServiceGetDeviceTypeInfoByIdOutput, error) {
	return callTyped[WebIscmAppServiceGetDeviceTypeInfoByIdOutput](ctx, c, WebIscmAppServiceGetDeviceTypeInfoById, input)
}

func (c *Client) WebIscmAppServiceGetMaterialList(ctx context.Context) (WebIscmAppServiceGetMaterialListOutput, error) {
	return callTyped[WebIscmAppServiceGetMaterialListOutput](ctx, c, WebIscmAppServiceGetMaterialList, nil)
}

func (c *Client) WebIscmAppServiceGetMaxDeviceIdByPsId(ctx context.Context, input WebIscmAppServiceGetMaxDeviceIdByPsIdInput) (WebIscmAppServiceGetMaxDeviceIdByPsIdOutput, error) {
	return callTyped[WebIscmAppServiceGetMaxDeviceIdByPsIdOutput](ctx, c, WebIscmAppServiceGetMaxDeviceIdByPsId, input)
}

func (c *Client) WebIscmAppServiceGetModelPoints(ctx context.Context, input WebIscmAppServiceGetModelPointsInput) (WebIscmAppServiceGetModelPointsOutput, error) {
	return callTyped[WebIscmAppServiceGetModelPointsOutput](ctx, c, WebIscmAppServiceGetModelPoints, input)
}

func (c *Client) WebIscmAppServiceGetMoneyUnitList(ctx context.Context) (WebIscmAppServiceGetMoneyUnitListOutput, error) {
	return callTyped[WebIscmAppServiceGetMoneyUnitListOutput](ctx, c, WebIscmAppServiceGetMoneyUnitList, nil)
}

func (c *Client) WebIscmAppServiceGetNationList(ctx context.Context) (WebIscmAppServiceGetNationListOutput, error) {
	return callTyped[WebIscmAppServiceGetNationListOutput](ctx, c, WebIscmAppServiceGetNationList, nil)
}

func (c *Client) WebIscmAppServiceGetOrgList(ctx context.Context) (WebIscmAppServiceGetOrgListOutput, error) {
	return callTyped[WebIscmAppServiceGetOrgListOutput](ctx, c, WebIscmAppServiceGetOrgList, nil)
}

func (c *Client) WebIscmAppServiceGetOrgUserMapData(ctx context.Context) (WebIscmAppServiceGetOrgUserMapDataOutput, error) {
	return callTyped[WebIscmAppServiceGetOrgUserMapDataOutput](ctx, c, WebIscmAppServiceGetOrgUserMapData, nil)
}

func (c *Client) WebIscmAppServiceGetPointInfo(ctx context.Context) (WebIscmAppServiceGetPointInfoOutput, error) {
	return callTyped[WebIscmAppServiceGetPointInfoOutput](ctx, c, WebIscmAppServiceGetPointInfo, nil)
}

func (c *Client) WebIscmAppServiceGetPointInfoPage(ctx context.Context) (WebIscmAppServiceGetPointInfoPageOutput, error) {
	return callTyped[WebIscmAppServiceGetPointInfoPageOutput](ctx, c, WebIscmAppServiceGetPointInfoPage, nil)
}

func (c *Client) WebIscmAppServiceGetPowerDevice(ctx context.Context) (WebIscmAppServiceGetPowerDeviceOutput, error) {
	return callTyped[WebIscmAppServiceGetPowerDeviceOutput](ctx, c, WebIscmAppServiceGetPowerDevice, nil)
}

func (c *Client) WebIscmAppServiceGetPowerDeviceChannl(ctx context.Context, input WebIscmAppServiceGetPowerDeviceChannlInput) (WebIscmAppServiceGetPowerDeviceChannlOutput, error) {
	return callTyped[WebIscmAppServiceGetPowerDeviceChannlOutput](ctx, c, WebIscmAppServiceGetPowerDeviceChannl, input)
}

func (c *Client) WebIscmAppServiceGetPowerDeviceFactory(ctx context.Context) (WebIscmAppServiceGetPowerDeviceFactoryOutput, error) {
	return callTyped[WebIscmAppServiceGetPowerDeviceFactoryOutput](ctx, c, WebIscmAppServiceGetPowerDeviceFactory, nil)
}

func (c *Client) WebIscmAppServiceGetPowerDeviceFactoryListCount(ctx context.Context) (WebIscmAppServiceGetPowerDeviceFactoryListCountOutput, error) {
	return callTyped[WebIscmAppServiceGetPowerDeviceFactoryListCountOutput](ctx, c, WebIscmAppServiceGetPowerDeviceFactoryListCount, nil)
}

func (c *Client) WebIscmAppServiceGetPowerDeviceInfo(ctx context.Context, input WebIscmAppServiceGetPowerDeviceInfoInput) (WebIscmAppServiceGetPowerDeviceInfoOutput, error) {
	return callTyped[WebIscmAppServiceGetPowerDeviceInfoOutput](ctx, c, WebIscmAppServiceGetPowerDeviceInfo, input)
}

func (c *Client) WebIscmAppServiceGetPowerDeviceModelList(ctx context.Context, input WebIscmAppServiceGetPowerDeviceModelListInput) (WebIscmAppServiceGetPowerDeviceModelListOutput, error) {
	return callTyped[WebIscmAppServiceGetPowerDeviceModelListOutput](ctx, c, WebIscmAppServiceGetPowerDeviceModelList, input)
}

func (c *Client) WebIscmAppServiceGetPowerDeviceModelTechList(ctx context.Context, input WebIscmAppServiceGetPowerDeviceModelTechListInput) (WebIscmAppServiceGetPowerDeviceModelTechListOutput, error) {
	return callTyped[WebIscmAppServiceGetPowerDeviceModelTechListOutput](ctx, c, WebIscmAppServiceGetPowerDeviceModelTechList, input)
}

func (c *Client) WebIscmAppServiceGetPowerDeviceTypeList(ctx context.Context) (WebIscmAppServiceGetPowerDeviceTypeListOutput, error) {
	return callTyped[WebIscmAppServiceGetPowerDeviceTypeListOutput](ctx, c, WebIscmAppServiceGetPowerDeviceTypeList, nil)
}

func (c *Client) WebIscmAppServiceGetPowerPlanList(ctx context.Context) (WebIscmAppServiceGetPowerPlanListOutput, error) {
	return callTyped[WebIscmAppServiceGetPowerPlanListOutput](ctx, c, WebIscmAppServiceGetPowerPlanList, nil)
}

func (c *Client) WebIscmAppServiceGetPowerStationInfo(ctx context.Context, input WebIscmAppServiceGetPowerStationInfoInput) (WebIscmAppServiceGetPowerStationInfoOutput, error) {
	return callTyped[WebIscmAppServiceGetPowerStationInfoOutput](ctx, c, WebIscmAppServiceGetPowerStationInfo, input)
}

func (c *Client) WebIscmAppServiceGetPowerStationList(ctx context.Context) (WebIscmAppServiceGetPowerStationListOutput, error) {
	return callTyped[WebIscmAppServiceGetPowerStationListOutput](ctx, c, WebIscmAppServiceGetPowerStationList, nil)
}

func (c *Client) WebIscmAppServiceGetPsTreeMenu(ctx context.Context, input WebIscmAppServiceGetPsTreeMenuInput) (WebIscmAppServiceGetPsTreeMenuOutput, error) {
	return callTyped[WebIscmAppServiceGetPsTreeMenuOutput](ctx, c, WebIscmAppServiceGetPsTreeMenu, input)
}

func (c *Client) WebIscmAppServiceGetSysHomeList2(ctx context.Context, input WebIscmAppServiceGetSysHomeList2Input) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, WebIscmAppServiceGetSysHomeList2, input)
}

func (c *Client) WebIscmAppServiceGetSysMenu(ctx context.Context, input WebIscmAppServiceGetSysMenuInput) (WebIscmAppServiceGetSysMenuOutput, error) {
	return callTyped[WebIscmAppServiceGetSysMenuOutput](ctx, c, WebIscmAppServiceGetSysMenu, input)
}

func (c *Client) WebIscmAppServiceGetUserMenuLs(ctx context.Context, input WebIscmAppServiceGetUserMenuLsInput) (WebIscmAppServiceGetUserMenuLsOutput, error) {
	return callTyped[WebIscmAppServiceGetUserMenuLsOutput](ctx, c, WebIscmAppServiceGetUserMenuLs, input)
}

func (c *Client) WebIscmAppServiceGetVillageList(ctx context.Context) (WebIscmAppServiceGetVillageListOutput, error) {
	return callTyped[WebIscmAppServiceGetVillageListOutput](ctx, c, WebIscmAppServiceGetVillageList, nil)
}

func (c *Client) WebIscmAppServiceModelPointsPage(ctx context.Context, input WebIscmAppServiceModelPointsPageInput) (WebIscmAppServiceModelPointsPageOutput, error) {
	return callTyped[WebIscmAppServiceModelPointsPageOutput](ctx, c, WebIscmAppServiceModelPointsPage, input)
}

func (c *Client) WebIscmAppServiceQueryDeviceListForBackSys(ctx context.Context, input WebIscmAppServiceQueryDeviceListForBackSysInput) (WebIscmAppServiceQueryDeviceListForBackSysOutput, error) {
	return callTyped[WebIscmAppServiceQueryDeviceListForBackSysOutput](ctx, c, WebIscmAppServiceQueryDeviceListForBackSys, input)
}

func (c *Client) WebIscmAppServiceQueryDutyType(ctx context.Context) (WebIscmAppServiceQueryDutyTypeOutput, error) {
	return callTyped[WebIscmAppServiceQueryDutyTypeOutput](ctx, c, WebIscmAppServiceQueryDutyType, nil)
}

func (c *Client) WebIscmAppServiceUpdatePointInfo(ctx context.Context, input WebIscmAppServiceUpdatePointInfoInput) (json.RawMessage, error) {
	return callTyped[json.RawMessage](ctx, c, WebIscmAppServiceUpdatePointInfo, input)
}

func (c *Client) WebIscmAppServiceViewDeviceModel(ctx context.Context) (WebIscmAppServiceViewDeviceModelOutput, error) {
	return callTyped[WebIscmAppServiceViewDeviceModelOutput](ctx, c, WebIscmAppServiceViewDeviceModel, nil)
}

func (c *Client) WebIscmAppServiceViewDeviceParameter(ctx context.Context) (WebIscmAppServiceViewDeviceParameterOutput, error) {
	return callTyped[WebIscmAppServiceViewDeviceParameterOutput](ctx, c, WebIscmAppServiceViewDeviceParameter, nil)
}
