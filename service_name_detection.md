# Service name detection algorithms

* [Java](#java)
    * [Spring Boot](#spring-boot)
    * [Java Enterprise (JEE)](#java-enterprise-jee)
        * [EAR deployments](#ear-deployments)
        * [WAR deployments](#war-deployments)
        * [Weblogic](#weblogic)
        * [Websphere traditional](#websphere-traditional)
        * [Jboss/Wildfly](#jbosswildfly)
        * [Tomcat](#tomcat)
* [Node JS](#node-js)

This document aims to describe the logic behind improved service name detection.

## Java

### Spring Boot

This algorithm is disabled by default. It kicks in if the feature flag
_system\_probe\_config.process\_service\_inference.use\_improved\_algorithm_ is _true_

Spring boot is sourcing application name and version from the following properties:

    spring.application.name

    spring.application.version

The usual property source priority is as follows (in **bold** the one we can _easily_ intercept with an early sight
without running the app):

1. Default properties (specified by setting SpringApplication.setDefaultProperties).
2. @PropertySource annotations on @Configuration classes.
3. **Config data (such as application.properties files).**
4. **OS environment variables.**
5. **Java System properties (System.getProperties()).**
6. JNDI attributes from java:comp/env.
7. ServletContext init parameters.
8. ServletConfig init parameters.
9. **Properties from SPRING\_APPLICATION\_JSON (inline JSON embedded in an environment variable or system property).**
10. **Command line arguments.**

Config data files are considered in the following order:

1. Application properties packaged inside the jar (application.properties and YAML variants).
2. Profile-specific application properties packaged inside your jar (application-{profile}.properties and YAML
   variants).
3. Application properties outside of your packaged jar (application.properties and YAML variants).
4. Profile-specific application properties outside of your packaged jar (application-{profile}.properties and YAML
   variants).

The location is specified by` spring.config.name, spring.config.location, and spring.config.additional-location`, used
very early to determine which files have to be loaded. They must be defined as an environment property (typically an OS
environment variable, a system property, or a command-line argument).

As well as application property files, Spring Boot will also attempt to load profile-specific files using the naming
convention application-{profile}. For example, if your application activates a profile named prod and uses YAML files,
then both application.yaml and application-prod.yaml will be considered.

The choice of a profile is driven by the property `spring.profiles.active`

Profile-specific properties are loaded from the same locations as standard application.properties, with profile-specific
files always overriding the non-specific ones. If several profiles are specified, a last-wins strategy applies. For
example, if profiles prod,live are specified by the spring.profiles.active property, values in
application-prod.properties can be overridden by those in application-live.properties.

The full configuration reference is
here: <https://docs.spring.io/spring-boot/docs/current/reference/htmlsingle/#features.external-config>

In the agent we are applying the same search strategy for every java process that runs a standalone jar (with the -jar
argument). Other archives (like .war) are excluded (multi service case).

If the jar is a spring boot application (usually holding a BOOT-INF directory inside) we will try to locate the
application name among those properties. For simplicity and performance impacts, the algorithm on the agent is not
recursing on jar packaged inside the jar. It will only be able to locate properties if packaged in the first level
classpath

The java tracer, on the other hand, does not try to reproduce the spring boot property loading but instruments the
environment hence using the real mechanism. The service name inference is anyway limited to the jar application (not
extending WebApplicationListener) to avoid setting a service name for an application being deployed as a war (hence the
multi service use case applies here)

### Java Enterprise (JEE)

The aim of this algorithm is to be able to best guess the following information:

1. The vendor (i.e. weblogic, websphere, tomcat, jboss, jetty, …)
2. The domain or server name
3. The context root of web application deployed

While (1) and (2) can be useful as hint for the user to understand what has been discovered, the (3) is fundamental
because in this scenario, without an explicit DD\_SERVICE, the java tracer uses the context root as span entry point
service name

Also, that algorithm improvement is disabled by default. It kicks in if the feature flag
_system\_probe\_config.process\_service\_inference.use\_improved\_algorithm_ is _true_

As a general reminder, there could be a couple of well known deployment for web applications:

1. War based: allows to package a single web application
2. Ear based: allows packaging several components (web apps, ejbs, etc...)
   Generally speaking, also, war and ear are usually archives, but they can also be deployed as exploded (hence
   uncompressed directories).

#### EAR deployments

This case is the easiest one since the EE specs for ear deployments defines in a clear way how one web application is
mapped to a root web context.

That file is put under _META-INF/application.xml_ and, for looks like (full xsd
schema [here](https://jakarta.ee/xml/ns/jakartaee/application_9.xsd))

```xml
<?xml version="1.0" encoding="UTF-8"?>
<application xmlns="http://java.sun.com/xml/ns/javaee" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
             xsi:schemaLocation="http://java.sun.com/xml/ns/javaee http://java.sun.com/xml/ns/javaee/application_6.xsd"
             version="6">
    <display-name>some name</display-name>
    <module>
        <web>
            <web-uri>mywebapp-1.0-SNAPSHOT</web-uri>
            <context-root>my-web-app</context-root>
        </web>
    </module>
    ...
    ...
    <library-directory>lib</library-directory>
</application>
```

For each **web** module we can then extract the **context-root**

#### WAR deployments

War deployment is completely vendor dependent. The sections below will detail the logic for each application server we
support.

Please note that, right now, we’ll **not** support autodeploy kind of deployment that are not really made for production
grade usage. For autodeploy it’s meant:

- War files put under webapps dir that are automatically deployed
- War files put under autodeploy weblogic folder
- ….

#### Weblogic

On weblogic, for simplicity, we’ll support only staged deployments.

Weblogic starts a JVM instance per domain node. The best would be to have access to env variables but today we do not
have them in the agent processinfo struct. However we can alternatively do some logic with cwd and cmd line

Given a classic weblogic startup cmd line

`221 /rosetta/rosetta /u01/jdk/bin/java -server -Djava.security.egd=file:/dev/./urandom -cp /u01/oracle/wlserver/server/lib/weblogic-launcher.jar -Dlaunch.use.env.classpath=true -Dweblogic.Name=AdminServer -Djava.security.policy=/u01/oracle/wlserver/server/lib/weblogic.policy -Dweblogic.ProductionModeEnabled=true -Djava.system.class.loader=com.oracle.classloader.weblogic.LaunchClassLoader -javaagent:/u01/oracle/wlserver/server/lib/debugpatch-agent.jar -da -Dwls.home=/u01/oracle/wlserver/server -Dweblogic.home=/u01/oracle/wlserver/server weblogic.Server`

1. Determine that’s weblogic. That’s “easy” just look if the java main class is **weblogic.Server**
2. Determine the domain home: it’s the cwd of the process

```
[oracle@0eeb1eb47462` `oracle]$` `readlink` `-e` `/proc/221/cwd`
    /u01/oracle/user_projects/domains/base_domain
```

3. Determine the weblogic server name (can be handy). Take it from sysprop **weblogic.Name**
4. Parse the xml configuration under _\<domain\_base>/config/config.xml_
    1. Locate _app-deployment_ tags
    2. Filter the ones having _target_ equals to the name of the server
    3. Look at staging mode in the tag _staging-mode_
    4. Look and the tag _name_ (it’s the deployment name)
    5. Take the war file/dir path in the tag _target_
        1. If the staging-mode is _stage_ the war will be located under _\<domain\_base>/servers/\<server\_name>
           /stage/\<name>/_
        2. Otherwise, the _target_ tag will hold the path to the war file either absolute either to be resolved with
           respect to _\<domain\_base>_ directory
5. Now that we have a chance to locate the war file (or a directory if exploded) the context root may be defined on
   a [vendor specific](https://docs.oracle.com/cd/E24329_01/web.1211/e21049/weblogic_xml.htm#WBAPP577) file under
   _META-INF/weblogic.xml_
    1. The context root is on under the xml path _/weblogic-web-app/context-root_
6. If the weblogic.xml is missing or the context-root is not defined, we’ll default to the war name (without .war
   extension)

#### Websphere traditional

IBM provides a couple of well known application servers:

- Websphere: the traditional application server, under license, used often by big corp.
- Openliberty: the lightweight brother, free for use.

In this section we’ll only refer to websphere traditional.

Given an example of startup cmdline (dumped from a real /proc)

    /rosetta/rosetta /opt/IBM/WebSphere/AppServer/java/8.0/bin/java -Dosgi.install.area=/opt/IBM/WebSphere/AppServer -Dwas.status.socket=33635 -Dosgi.configuration.area=/opt/IBM/WebSphere/AppServer/profiles/AppSrv01/servers/server1/configuration -Djava.awt.headless=true -Dosgi.framework.extensions=com.ibm.cds,com.ibm.ws.eclipse.adaptors -Xshareclasses:name=webspherev9_8.0_64_%g,nonFatal -Dcom.ibm.xtq.processor.overrideSecureProcessing=true -Xcheck:dump -Djava.security.properties=/opt/IBM/WebSphere/AppServer/properties/java.security -Djava.security.policy=/opt/IBM/WebSphere/AppServer/properties/java.policy -Dcom.ibm.CORBA.ORBPropertyFilePath=/opt/IBM/WebSphere/AppServer/properties -Xbootclasspath/p:/opt/IBM/WebSphere/AppServer/java/8.0/jre/lib/ibmorb.jar -classpath /opt/IBM/WebSphere/AppServer/profiles/AppSrv01/properties:/opt/IBM/WebSphere/AppServer/properties:/opt/IBM/WebSphere/AppServer/lib/startup.jar:/opt/IBM/WebSphere/AppServer/lib/bootstrap.jar:/opt/IBM/WebSphere/AppServer/lib/lmproxy.jar:/opt/IBM/WebSphere/AppServer/lib/urlprotocols.jar:/opt/IBM/WebSphere/AppServer/deploytool/itp/batchboot.jar:/opt/IBM/WebSphere/AppServer/deploytool/itp/batch2.jar:/opt/IBM/WebSphere/AppServer/java/8.0/lib/tools.jar -Dibm.websphere.internalClassAccessMode=allow -verbose:gc -Xverbosegclog:/opt/IBM/WebSphere/AppServer/profiles/AppSrv01/logs/server1/verbosegc.%seq.log,10,7000 -Xms50m -Xmx1962m -Xcompressedrefs -Xscmaxaot12M -Xscmx90M -Dws.ext.dirs=/opt/IBM/WebSphere/AppServer/java/8.0/lib:/opt/IBM/WebSphere/AppServer/profiles/AppSrv01/classes:/opt/IBM/WebSphere/AppServer/classes:/opt/IBM/WebSphere/AppServer/lib:/opt/IBM/WebSphere/AppServer/installedChannels:/opt/IBM/WebSphere/AppServer/lib/ext:/opt/IBM/WebSphere/AppServer/web/help:/opt/IBM/WebSphere/AppServer/deploytool/itp/plugins/com.ibm.etools.ejbdeploy/runtime -Dderby.system.home=/opt/IBM/WebSphere/AppServer/derby -Dcom.ibm.itp.location=/opt/IBM/WebSphere/AppServer/bin -Djava.util.logging.configureByServer=true -Duser.install.root=/opt/IBM/WebSphere/AppServer/profiles/AppSrv01 -Djava.ext.dirs=/opt/IBM/WebSphere/AppServer/tivoli/tam:/opt/IBM/WebSphere/AppServer/javaext:/opt/IBM/WebSphere/AppServer/java/8.0/jre/lib/ext -Djavax.management.builder.initial=com.ibm.ws.management.PlatformMBeanServerBuilder -Dpython.cachedir=/opt/IBM/WebSphere/AppServer/profiles/AppSrv01/temp/cachedir -Dwas.install.root=/opt/IBM/WebSphere/AppServer -Djava.util.logging.manager=com.ibm.ws.bootstrap.WsLogManager -Dserver.root=/opt/IBM/WebSphere/AppServer/profiles/AppSrv01 -Dcom.ibm.security.jgss.debug=off -Dcom.ibm.security.krb5.Krb5Debug=off -Djava.util.prefs.userRoot=/home/was/ -Xnoloa -Djava.library.path=/opt/IBM/WebSphere/AppServer/lib/native/linux/x86_64/:/opt/IBM/WebSphere/AppServer/java/8.0/jre/lib/amd64/compressedrefs:/opt/IBM/WebSphere/AppServer/java/8.0/jre/lib/amd64:/opt/IBM/WebSphere/AppServer/bin:/opt/IBM/WebSphere/AppServer/nulldllsdir:/usr/lib64:/usr/lib: -Djava.endorsed.dirs=/opt/IBM/WebSphere/AppServer/endorsed_apis:/opt/IBM/WebSphere/AppServer/java/8.0/jre/lib/endorsed -Djava.security.auth.login.config=/opt/IBM/WebSphere/AppServer/profiles/AppSrv01/properties/wsjaas.conf -Djava.security.policy=/opt/IBM/WebSphere/AppServer/profiles/AppSrv01/properties/server.policy com.ibm.wsspi.bootstrap.WSPreLauncher -nosplash -application com.ibm.ws.bootstrap.WSLauncher com.ibm.ws.runtime.WsServer /opt/IBM/WebSphere/AppServer/profiles/AppSrv01/config DefaultCell01 DefaultNode01 server1

Here we should match

- `com.ibm.ws.runtime.WsServer` that’s the main class being invoked by WSLauncher
- The system property `server.root `that’s the root server directory

There is also the need to parse the last three parameters of the command line that here will be referred as

* cell_name
* node_name
* server_name

Once the vendor has been identified as websphere, the deployments can be discovered with the following algorithm:

1. For each directory in `<server_root>/cells/<cell_name>/applications/<app_name>.ear/deployments/<deployment_name>/`

    1. Parse the `deployment.xml `file
    2. Lookup the id of the `deploymentTargets` by matching the one having the same `nodeName` and `name` (server)
       attributes
    3. Verify that the deployment has a `targetMappings` with id matching the one above that’s `enabled=true`

Example of a deployment.xml file

```xml
<?xml version="1.0" encoding="UTF-8"?>
<appdeployment:Deployment xmlns:appdeployment="http://www.ibm.com/websphere/appserver/schemas/5.0/appdeployment.xmi"
                          xmlns:xmi="http://www.omg.org/XMI" xmi:version="2.0" xmi:id="Deployment_1710254881381">
    <deployedObject xmi:type="appdeployment:ApplicationDeployment" xmi:id="ApplicationDeployment_1710254881381"
                    deploymentId="0" startingWeight="1" binariesURL="$(APP_INSTALL_ROOT)/DefaultCell01/sample_war.ear"
                    useMetadataFromBinaries="false" enableDistribution="true" createMBeansForResources="true"
                    reloadEnabled="false" appContextIDForSecurity="href:DefaultCell01/sample_war"
                    filePermission=".*\.dll=755#.*\.so=755#.*\.a=755#.*\.sl=755" allowDispatchRemoteInclude="false"
                    allowServiceRemoteInclude="false" asyncRequestDispatchType="DISABLED" standaloneModule="true"
                    enableClientModule="false">
        <targetMappings xmi:id="DeploymentTargetMapping_1710254881382" enable="true"
                        target="ServerTarget_1710254881382"/>
        <classloader xmi:id="Classloader_1710254881382" mode="PARENT_FIRST"/>
        <modules xmi:type="appdeployment:WebModuleDeployment" xmi:id="WebModuleDeployment_1710254881382"
                 deploymentId="1" startingWeight="10000" uri="sample.war" containsEJBContent="0">
            <targetMappings xmi:id="DeploymentTargetMapping_1710254881383" target="ServerTarget_1710254881382"/>
            <classloader xmi:id="Classloader_1710254881383"/>
        </modules>
        <properties xmi:id="Property_1710254881382" name="metadata.complete" value="true"/>
    </deployedObject>
    <deploymentTargets xmi:type="appdeployment:ServerTarget" xmi:id="ServerTarget_1710254881382" name="server1"
                       nodeName="DefaultNode01"/>
</appdeployment:Deployment>
```

2. Extract the content roots, if any, on the `application.xml` file that can be found
   under `<server_root>/config/cells/<cell_name>/applications/<app_name>.ear/deployments/<deployment_name>/META-INF/application.xml`

#### jboss/wildfly

JBoss can be started in standalone (single node) or in domain (clustered) mode. This won’t change the overall algorithm
but it will change the way the deployments are looked up.

1. Determine if it’s standalone or domain mode. Main classes are
    1. Standalone: `org.jboss.as.standalone`
    2. Domain: `org.jboss.as.server`
2. Determine the server home.
    1. The easy case (works for standalone): it’s the value of the system property jboss.server.base.dir
    2. If the above is missing we can derive that one from the `logging.configuration` system property. This usually
       always points to a file in the domain config dir. Just walk up two levels
3. Determine the configuration file:
    1. If -c, –domain-config or –server-config are provided, take the configuration file from that program argument
       value
    2. However, defaults to domain.xml for domain and standalone.xml for standalone
4. Determine the active deployments for a standalone instance
    1. Extract the active deployments from $/server/deployments xml nodes of standalone.xml (deployments are enabled by
       default unless the xml attribute enabled="false” is explicitly set). Take the sha1 and runtime-name attributes
5. Determine the active deployments for a domain instance
    1. Determine the service name from the command line: it’s a system property like -D\[Server:\<server\_name>].
       Example -D\[Server:server-one]
    2. Extract the server group from domain/configuration/host.xml under the xm path $/host/servers
    3. Parse the domain.xml file
        1. Extract name and runtime-name of enabled deployments (not having attribute enabled=”false”) under
           $/domain/server-groups/server-group\[name=\<the\_one\_parsed\_above>]/deployments
        2. For each name found above, match that name on $/domain/server-groups

The `host.xml` file looks like:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<servers>
    <server name="server-one" group="main-server-group"/>
    <server name="server-two" group="main-server-group" auto-start="true">
        <jvm name="default"/>
        <socket-bindings port-offset="150"/>
    </server>
    <server name="server-three" group="other-server-group" auto-start="false">
        <jvm name="default"/>
        <socket-bindings port-offset="250"/>
    </server>
</servers>
```

Now let's extract the directory name for each deployment.

Given this example of deployment xml nodes:

```xml

<server>
    <deployments>
        <deployment name="untitled.ear" runtime-name="untitled.ear">
            <content sha1="38ed0f5eadb9369f1ed96cd936559bce7dc77628"/>
        </deployment>
    </deployments>
</server>
```

1. Take the sha1 in the form of `xxyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyy `where **xx** are the first two characters and
   yyyyy.. the rest.
2. Extract the content root from data/content/xx/yyyyy../content (it can be a dir or an archive)

3. The context extraction works in the following way:
    - It’s an EAR -> standard parsing of `application.xml`
    - It’s a WAR
        - Similarly to weblogic, jboss has a vendor dependent mechanism to define the context-root. It’s in a file under
          _WEB-INF/jboss-web.xml_ <https://docs.jboss.org/jbossas/guides/webguide/r2/en/html/ch06.html>
        - If there is no vendor dependent customizations, the war name (without extension) is used as default context
          root.

Sample of a JBoss command line launch (in domain mode)

`/home/app/.sdkman/candidates/java/17.0.4.1-tem/bin/java --add-exports=java.base/sun.nio.ch=ALL-UNNAMED --add-exports=jdk.unsupported/sun.reflect=ALL-UNNAMED --add-exports=jdk.unsupported/sun.misc=ALL-UNNAMED -D[Server:server-one]  -D[pcid:780891833] -Xms64m -Xmx512m -server -XX:MetaspaceSize=96m -XX:MaxMetaspaceSize=256m -Djava.awt.headless=true -Djava.net.preferIPv4Stack=true -Djboss.home.dir=/opt/jboss -Djboss.modules.system.pkgs=org.jboss.byteman -Djboss.server.log.dir=/opt/jboss/domain/servers/server-one/log -Djboss.server.temp.dir=/opt/jboss/domain/servers/server-one/tmp -Djboss.server.data.dir=/opt/jboss/domain/servers/server-one/data -Dorg.jboss.boot.log.file=/opt/jboss/domain/servers/server-one/log/server.log -Dlogging.configuration=file:/opt/jboss/domain/configuration/default-server-logging.properties -jar /opt/jboss/jboss-modules.jar -mp /opt/jboss/modules org.jboss.as.server`

#### Tomcat

Tomcat allows defining custom context roots by leveraging the concept of
context( <https://tomcat.apache.org/tomcat-9.0-doc/config/context.html>).

A context can be defined in several places and a lower order (in that list) file can override higher ones:

- In conf/server.xml
- In conf/\[engine]/\[host]/\<appname>.xml
- In webapps/\<appname>/META-INF/context.xml

Although the context can be composed in this way, the context root (inferred through the context attribute **_path_**)
can only be set statically in the main server.xml file. Otherwise the name of the webapp will be used to define the
context root. In fact, after some tests, defining a _path_ in an inner context will result in tomcat ignoring that
path (it’s explicitly logged).

Also, the documentation states:
> The context path of this web application, which is matched against the beginning of each request URI to select the
> appropriate web application for processing. All of the context paths within a particular Host must be unique. If you
> specify a context path of an empty string (""), you are defining the default web application for this Host, which will
> process all requests not assigned to other Contexts.
> The value of this field must not be set except when statically defining a Context in server.xml, as it will be inferred
> from the filenames used for either the .xml context file or the docBase.

The algorithm will then be:

- For every Host h in conf/server.xml
    - Parse the _appBase_ dir (usually relative to catalina.base)
    - For each Context element
        - Map _docBase_ (the application name) to _path_ (the context root) if both defined
        - Derive the context root of remaining applications (dir or war) in _appBase_

The default algorithm derives a context root from a filename. It’s slightly different from what is applied by other
application servers.

Given a file format like _.+(#.\*)\*(##\[0-9]+)? ,_ we can identify:

- The path separated by _#_ (replace _#_ with _/_)
- A version number (coming after the _##_) that can be ignored since not participating to context root

The following table recaps the algorithm:

|                  |                     |                  |                    |                                                 |
|------------------|---------------------|------------------|--------------------|-------------------------------------------------|
| **Context Path** | **Context Version** | **Context Name** | **Base File Name** | **Example File Names (.xml, .war & directory)** |
| /foo             | _None_              | /foo             | foo                | foo.xml, foo.war, foo                           |
| /foo/bar         | _None_              | /foo/bar         | foo#bar            | foo#bar.xml, foo#bar.war, foo#bar               |
| _Empty String_   | _None_              | _Empty String_   | ROOT               | ROOT.xml, ROOT.war, ROOT                        |
| /foo             | 42                  | /foo##42         | foo##42            | foo##42.xml, foo##42.war, foo##42               |
| /foo/bar         | 42                  | /foo/bar##42     | foo#bar##42        | foo#bar##42.xml, foo#bar##42.war, foo#bar##42   |
| _Empty String_   | 42                  | ##42             | ROOT##42           | ROOT##42.xml, ROOT##42.war, ROOT##42            |

## Node JS

For node the algorithm will lookup the nearest package.json file starting from the js entrypoint file directory (i.e.
index.js) and walking up till the root. The first package.json file that’s found will be parsed and, if it contains a
name field, its value will be used as service name candidate.

The entrypoint script is the first argument that ends with **.js** and is not part of the `require` argument (**-r,
–require**). This option is used to manually add modules to preload.

If no package.json is found or if its parsing does not allow to extract the name field, the default value **node** is
used
